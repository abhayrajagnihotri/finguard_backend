
package risk

import (
	"strings"
	"time"
)

// Config holds the tunable thresholds used by all risk rules.
// Values are loaded from environment variables in main.go.
type Config struct {
	HighAmountThreshold int64
	MaxTransactions     int
	Window              time.Duration
}

// Input carries every signal the risk engine needs for one transaction.
// All fields are optional — omitted fields simply skip their associated rule.
type Input struct {
	AmountMinor         int64
	RecentCount         int
	CountryCode         string
	ExpectedCountryCode string

	// UserLimitMinor is the per-customer transaction cap stored in users.txn_limit_minor.
	// When non-zero, the EXCEEDS_USER_LIMIT rule is active.
	UserLimitMinor int64
}

// Assessment is the complete result of one risk evaluation.
type Assessment struct {
	RiskScore      int       `json:"risk_score"`
	RiskLevel      string    `json:"risk_level"`   // "Low", "Medium", or "High"
	TriggeredRules []string  `json:"triggered_rules"`
	Decision       string    `json:"decision"`
	AssessedAt     time.Time `json:"assessed_at"`
}

// NewConfig returns sensible defaults.
// Callers in main.go override individual fields from env vars.
func NewConfig() Config {
	return Config{
		HighAmountThreshold: 5_000_000, // ₹50,000 in paise
		MaxTransactions:     3,
		Window:              5 * time.Minute,
	}
}

// Evaluate runs all risk rules against input and returns an Assessment.
//
// Scoring summary:
//   EXCEEDS_USER_LIMIT  +50  (transaction beats the customer's own cap)
//   HIGH_AMOUNT         +40  (beats the global high-amount threshold)
//   HIGH_VELOCITY       +35  (too many transactions in the recent window)
//   UNUSUAL_COUNTRY     +30  (country differs from the customer's home country)
//
// Score is capped at 100.
//
// Decision thresholds:
//   score >= 60 → blocked
//   score >= 30 → review
//   score <  30 → approved
//
// RiskLevel bands:
//   score >= 60 → High
//   score >= 30 → Medium
//   score <  30 → Low
func Evaluate(input Input, config Config) Assessment {
	score := 0
	rules := make([]string, 0)

	// ── Rule 0: Transaction exceeds the customer's personal limit ──────────────
	// UserLimitMinor comes from users.txn_limit_minor; 0 means uncapped.
	// This rule fires before HIGH_AMOUNT so a limit breach is always visible
	// even when the global threshold is set higher.
	if input.UserLimitMinor > 0 && input.AmountMinor > input.UserLimitMinor {
		score += 50
		rules = append(rules, "EXCEEDS_USER_LIMIT")
	}

	// ── Rule 1: High transaction amount (global threshold) ────────────────────
	// Catches amounts that are abnormally large regardless of who is transacting.
	if input.AmountMinor > config.HighAmountThreshold {
		score += 40
		rules = append(rules, "HIGH_AMOUNT")
	}

	// ── Rule 2: High-velocity spending ───────────────────────────────────────
	// RecentCount is the number of transactions the customer already made in
	// the last window (counted before this transaction is inserted).
	if input.RecentCount >= config.MaxTransactions {
		score += 35
		rules = append(rules, "HIGH_VELOCITY")
	}

	// ── Rule 3: Unusual country ───────────────────────────────────────────────
	// Fires when the transaction's country differs from the customer's home
	// country stored in users.country_code.
	if input.ExpectedCountryCode != "" &&
		input.CountryCode != "" &&
		!strings.EqualFold(input.CountryCode, input.ExpectedCountryCode) {
		score += 30
		rules = append(rules, "UNUSUAL_COUNTRY")
	}

	// Cap score at 100 so callers can rely on the 0–100 range.
	if score > 100 {
		score = 100
	}

	// ── Decision ──────────────────────────────────────────────────────────────
	decision := "approved"
	if score >= 60 {
		decision = "blocked"
	} else if score >= 30 {
		decision = "review"
	}

	// ── Risk level classification ─────────────────────────────────────────────
	// Provides a human-readable band alongside the numeric score.
	//   Low    → score < 30   (no rules triggered, or only mild signals)
	//   Medium → 30 ≤ score < 60  (needs manual review)
	//   High   → score ≥ 60   (transaction blocked)
	riskLevel := "Low"
	if score >= 60 {
		riskLevel = "High"
	} else if score >= 30 {
		riskLevel = "Medium"
	}

	return Assessment{
		RiskScore:      score,
		RiskLevel:      riskLevel,
		TriggeredRules: rules,
		Decision:       decision,
		AssessedAt:     time.Now().UTC(),
	}
}
