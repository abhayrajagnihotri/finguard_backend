package main

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"finguard/internal/risk"
	"finguard/internal/routes"
	"finguard/internal/transaction"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env if present (ignored in production where env vars are set directly)
	_ = godotenv.Load()

	// ── Port ──────────────────────────────────────────────────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// ── Database ──────────────────────────────────────────────────────────────
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("database configuration failed: %v", err)
	}
	defer db.Close()

	if err := db.Ping(ctx); err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	// ── Risk config ───────────────────────────────────────────────────────────
	threshold := int64(5_000_000)
	if value := os.Getenv("RISK_HIGH_AMOUNT_THRESHOLD_MINOR"); value != "" {
		parsed, parseErr := strconv.ParseInt(value, 10, 64)
		if parseErr != nil || parsed <= 0 {
			log.Fatal("invalid RISK_HIGH_AMOUNT_THRESHOLD_MINOR")
		}
		threshold = parsed
	}

	riskConfig := risk.NewConfig()
	riskConfig.HighAmountThreshold = threshold

	// ── Router ────────────────────────────────────────────────────────────────
	router := gin.Default()

	// Register all API routes (POST + GET /api/v1/transactions, and future routes)
	routes.Register(router, db, transaction.RiskCfg{Config: riskConfig})

	// ── Start server ──────────────────────────────────────────────────────────
	log.Printf("FinGuard API listening on :%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
