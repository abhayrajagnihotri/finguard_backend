
package risk

import (
	"strings"
	"time"
)

type Config struct {
	HighAmountThreshold int64
	MaxTransactions     int
	Window              time.Duration
}

type Input struct {
	AmountMinor        int64
	RecentCount        int
	CountryCode        string
	ExpectedCountryCode string
}

type Assessment struct {
	RiskScore     int       `json:"risk_score"`
	TriggeredRules []string `json:"triggered_rules"`
	Decision      string    `json:"decision"`
	AssessedAt    time.Time `json:"assessed_at"`
}

func NewConfig() Config {
	return Config{
		HighAmountThreshold: 5_000_000, // ₹50,000 in paise
		MaxTransactions:     3,
		Window:              5 * time.Minute,
	}
}

func Evaluate(input Input, config Config) Assessment {
	score := 0
	rules := make([]string, 0)

	// Rule 1: High transaction amount.
	if input.AmountMinor > config.HighAmountThreshold {
		score += 40
		rules = append(rules, "HIGH_AMOUNT")
	}

	// Rule 2: Too many transactions in a short window.
	// RecentCount includes earlier transactions only.
	if input.RecentCount >= config.MaxTransactions {
		score += 35
		rules = append(rules, "HIGH_VELOCITY")
	}

	// Rule 3: Country differs from the known customer country.
	if input.ExpectedCountryCode != "" &&
		input.CountryCode != "" &&
		!strings.EqualFold(
			input.CountryCode,
			input.ExpectedCountryCode,
		) {
		score += 30
		rules = append(rules, "UNUSUAL_COUNTRY")
	}

	if score > 100 {
		score = 100
	}

	decision := "approved"
	if score >= 60 {
		decision = "blocked"
	} else if score >= 30 {
		decision = "review"
	}

	return Assessment{
		RiskScore:      score,
		TriggeredRules: rules,
		Decision:       decision,
		AssessedAt:     time.Now().UTC(),
	}
}
