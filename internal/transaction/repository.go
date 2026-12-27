package transaction

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Transaction is the full DB-backed transaction record.
type Transaction struct {
	ID               string    `json:"id"`
	CustomerID       string    `json:"customer_id"`
	AmountMinor      int64     `json:"amount_minor"`
	Currency         string    `json:"currency"`
	MerchantID       string    `json:"merchant_id"`
	CountryCode      string    `json:"country_code"`
	PaymentMethod    string    `json:"payment_method"`
	RiskScore        int       `json:"risk_score"`
	RiskDecision     string    `json:"risk_decision"`
	TriggeredRuleIDs []string  `json:"triggered_rule_ids"`
	AssessedAt       time.Time `json:"assessed_at"`
	CreatedAt        time.Time `json:"created_at"`
}

// ListParams controls pagination and optional filtering for ListAll.
type ListParams struct {
	CustomerID string // optional — filter by customer
	Limit      int    // 0 → default of 20
	Offset     int
}

// ListAll fetches transactions ordered by created_at descending.
func ListAll(ctx context.Context, db *pgxpool.Pool, p ListParams) ([]Transaction, error) {
	if p.Limit <= 0 {
		p.Limit = 20
	}

	query := `
		SELECT id, customer_id, amount_minor, currency,
		       merchant_id, country_code, payment_method,
		       risk_score, risk_decision, triggered_rule_ids,
		       assessed_at, created_at
		FROM transactions
		WHERE ($1::text IS NULL OR customer_id = $1)
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	var customerIDArg *string
	if p.CustomerID != "" {
		customerIDArg = &p.CustomerID
	}

	rows, err := db.Query(ctx, query, customerIDArg, p.Limit, p.Offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var txs []Transaction
	for rows.Next() {
		var tx Transaction
		if err := rows.Scan(
			&tx.ID, &tx.CustomerID, &tx.AmountMinor, &tx.Currency,
			&tx.MerchantID, &tx.CountryCode, &tx.PaymentMethod,
			&tx.RiskScore, &tx.RiskDecision, &tx.TriggeredRuleIDs,
			&tx.AssessedAt, &tx.CreatedAt,
		); err != nil {
			return nil, err
		}
		txs = append(txs, tx)
	}
	return txs, rows.Err()
}

// GetByID fetches a single transaction by its UUID.
// Returns pgx.ErrNoRows if no transaction with that ID exists.
func GetByID(ctx context.Context, db *pgxpool.Pool, id string) (Transaction, error) {
	var tx Transaction
	err := db.QueryRow(ctx, `
		SELECT id, customer_id, amount_minor, currency,
		       merchant_id, country_code, payment_method,
		       risk_score, risk_decision, triggered_rule_ids,
		       assessed_at, created_at
		FROM transactions
		WHERE id = $1`, id,
	).Scan(
		&tx.ID, &tx.CustomerID, &tx.AmountMinor, &tx.Currency,
		&tx.MerchantID, &tx.CountryCode, &tx.PaymentMethod,
		&tx.RiskScore, &tx.RiskDecision, &tx.TriggeredRuleIDs,
		&tx.AssessedAt, &tx.CreatedAt,
	)
	return tx, err
}

// CustomerCountry returns the home country of a customer from the users table.
func CustomerCountry(ctx context.Context, db *pgxpool.Pool, customerID string) (string, error) {
	var country string
	err := db.QueryRow(ctx, `
		SELECT country_code FROM users WHERE id = $1
	`, customerID).Scan(&country)
	return country, err
}

// CustomerLimit returns the per-customer transaction cap (txn_limit_minor)
// stored in the users table. The handler passes this to risk.Input so the
// EXCEEDS_USER_LIMIT rule can fire when the transaction beats the customer's
// personal limit, even if it stays under the global high-amount threshold.
func CustomerLimit(ctx context.Context, db *pgxpool.Pool, customerID string) (int64, error) {
	var limit int64
	err := db.QueryRow(ctx, `
		SELECT txn_limit_minor FROM users WHERE id = $1
	`, customerID).Scan(&limit)
	return limit, err
}

// CountRecentTransactions counts the customer's transactions in the last 5 minutes.
func CountRecentTransactions(ctx context.Context, db *pgxpool.Pool, customerID string) (int, error) {
	var count int
	err := db.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM transactions
		WHERE customer_id = $1
		  AND created_at >= NOW() - INTERVAL '5 minutes'
	`, customerID).Scan(&count)
	return count, err
}
