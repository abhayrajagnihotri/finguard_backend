package routes

import (
	"finguard/internal/transaction"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Register mounts all API routes onto the Gin engine.
// Add new handlers here as the API grows.
func Register(r *gin.Engine, db *pgxpool.Pool, riskCfg transaction.RiskCfg) {
	// Allow the React dev server (and production build) to call this API.
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:4173"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	txHandler := &transaction.Handler{
		DB:         db,
		RiskConfig: riskCfg.Config,
	}

	v1 := r.Group("/api/v1")
	{
		// POST /api/v1/transactions — create a new transaction with risk assessment
		v1.POST("/transactions", txHandler.CreateTransaction)

		// GET /api/v1/transactions — fetch all transactions (paginated)
		v1.GET("/transactions", txHandler.GetTransactions)

		// GET /api/v1/transactions/:id — fetch a specific transaction by UUID
		v1.GET("/transactions/:id", txHandler.GetTransactionByID)
	}
}
