package transaction

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"finguard/internal/risk"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RiskCfg is a thin wrapper so routes/router.go can pass risk.Config
// without importing the risk package directly.
type RiskCfg struct {
	Config risk.Config
}

// Handler holds the DB pool and risk config used by all transaction endpoints.
type Handler struct {
	DB         *pgxpool.Pool
	RiskConfig risk.Config
}

// CreateTransactionRequest is the expected JSON body for POST /api/v1/transactions.
type CreateTransactionRequest struct {
	CustomerID    string `json:"customer_id"    binding:"required"`
	AmountMinor   int64  `json:"amount_minor"   binding:"required,gt=0"`
	Currency      string `json:"currency"       binding:"required,len=3"`
	MerchantID    string `json:"merchant_id"    binding:"required"`
	CountryCode   string `json:"country_code"   binding:"required,len=2"`
	PaymentMethod string `json:"payment_method" binding:"required"`
}

// -----------------------------------------------------------------
// POST /api/v1/transactions
// Creates a new transaction, runs risk assessment, and persists it.
// -----------------------------------------------------------------
func (h *Handler) CreateTransaction(c *gin.Context) {
	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid transaction request"})
		return
	}

	req.CustomerID = strings.TrimSpace(req.CustomerID)
	req.MerchantID = strings.TrimSpace(req.MerchantID)
	req.Currency = strings.ToUpper(strings.TrimSpace(req.Currency))
	req.CountryCode = strings.ToUpper(strings.TrimSpace(req.CountryCode))
	req.PaymentMethod = strings.ToLower(strings.TrimSpace(req.PaymentMethod))

	if req.CustomerID == "" || req.MerchantID == "" || req.PaymentMethod == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "customer, merchant and payment method are required",
		})
		return
	}

	expectedCountry, err := CustomerCountry(c.Request.Context(), h.DB, req.CustomerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "unknown customer"})
			return
		}
		log.Printf("load customer failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not assess transaction risk"})
		return
	}

	recentCount, err := CountRecentTransactions(c.Request.Context(), h.DB, req.CustomerID)
	if err != nil {
		log.Printf("count recent transactions failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not assess transaction risk"})
		return
	}

	// Load the customer's personal transaction limit so the EXCEEDS_USER_LIMIT
	// rule in the risk engine can compare the amount against their specific cap,
	// not just the global threshold.
	userLimit, err := CustomerLimit(c.Request.Context(), h.DB, req.CustomerID)
	if err != nil {
		log.Printf("load customer limit failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not assess transaction risk"})
		return
	}

	assessment := risk.Evaluate(risk.Input{
		AmountMinor:         req.AmountMinor,
		RecentCount:         recentCount,
		CountryCode:         req.CountryCode,
		ExpectedCountryCode: expectedCountry,
		UserLimitMinor:      userLimit, // per-customer cap fetched above
	}, h.RiskConfig)

	triggeredRulesJSON, err := json.Marshal(assessment.TriggeredRules)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not encode risk assessment"})
		return
	}

	var tx Transaction
	err = h.DB.QueryRow(
		c.Request.Context(),
		`INSERT INTO transactions (
			customer_id, amount_minor, currency,
			merchant_id, country_code, payment_method,
			risk_score, risk_decision, triggered_rule_ids,
			assessed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, customer_id, amount_minor,
			currency, merchant_id, country_code,
			payment_method, risk_score, risk_decision,
			triggered_rule_ids, assessed_at, created_at`,
		req.CustomerID,
		req.AmountMinor,
		req.Currency,
		req.MerchantID,
		req.CountryCode,
		req.PaymentMethod,
		assessment.RiskScore,
		assessment.Decision,
		triggeredRulesJSON,
		assessment.AssessedAt,
	).Scan(
		&tx.ID, &tx.CustomerID, &tx.AmountMinor, &tx.Currency,
		&tx.MerchantID, &tx.CountryCode, &tx.PaymentMethod,
		&tx.RiskScore, &tx.RiskDecision, &triggeredRulesJSON,
		&tx.AssessedAt, &tx.CreatedAt,
	)
	if err != nil {
		log.Printf("create transaction failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create transaction"})
		return
	}

	if err := json.Unmarshal(triggeredRulesJSON, &tx.TriggeredRuleIDs); err != nil {
		log.Printf("decode triggered rules failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not read risk assessment"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "transaction created",
		"data":    tx,
	})
}

// -----------------------------------------------------------------
// GET /api/v1/transactions
// Returns a paginated list of transactions.
// Query params: customer_id (optional), limit (default 20), offset (default 0)
// -----------------------------------------------------------------
func (h *Handler) GetTransactions(c *gin.Context) {
	params := ListParams{
		CustomerID: c.Query("customer_id"),
	}

	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 || n > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer between 1 and 100"})
			return
		}
		params.Limit = n
	}

	if raw := c.Query("offset"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "offset must be a non-negative integer"})
			return
		}
		params.Offset = n
	}

	txs, err := ListAll(c.Request.Context(), h.DB, params)
	if err != nil {
		log.Printf("list transactions failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch transactions"})
		return
	}

	if txs == nil {
		txs = []Transaction{}
	}

	c.JSON(http.StatusOK, gin.H{
		"data":   txs,
		"count":  len(txs),
		"limit":  params.Limit,
		"offset": params.Offset,
	})
}

// -----------------------------------------------------------------
// GET /api/v1/transactions/:id
// Fetches a single transaction by its UUID.
// Returns 404 if no transaction with that ID exists.
// -----------------------------------------------------------------
func (h *Handler) GetTransactionByID(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "transaction id is required"})
		return
	}

	tx, err := GetByID(c.Request.Context(), h.DB, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "transaction not found"})
			return
		}
		log.Printf("get transaction by id failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not fetch transaction"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": tx,
	})
}
