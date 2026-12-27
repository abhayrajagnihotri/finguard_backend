package risk

import (
	"testing"
	"time"
)

func TestEvaluate(t *testing.T) {
	config := NewConfig()

	tests := []struct {
		name         string
		input        Input
		wantScore    int
		wantLevel    string // "Low", "Medium", or "High"
		wantDecision string
		wantRules    int
	}{
		// ── Existing cases ──────────────────────────────────────────────────────

		{
			name: "low risk",
			input: Input{
				AmountMinor: 50000,
			},
			wantScore:    0,
			wantLevel:    "Low",
			wantDecision: "approved",
			wantRules:    0,
		},
		{
			name: "high amount",
			input: Input{
				AmountMinor: 6000000,
			},
			wantScore:    40,
			wantLevel:    "Medium",
			wantDecision: "review",
			wantRules:    1,
		},
		{
			name: "high amount and velocity",
			input: Input{
				AmountMinor: 6000000,
				RecentCount: 3,
			},
			wantScore:    75,
			wantLevel:    "High",
			wantDecision: "blocked",
			wantRules:    2,
		},
		{
			name: "unusual country",
			input: Input{
				AmountMinor:         50000,
				CountryCode:         "US",
				ExpectedCountryCode: "IN",
			},
			wantScore:    30,
			wantLevel:    "Medium",
			wantDecision: "review",
			wantRules:    1,
		},

		// ── New: user-limit cases ───────────────────────────────────────────────

		// Amount exactly equals the limit — rule must NOT fire (limit is a cap,
		// not a ceiling; only strictly-greater amounts are flagged).
		{
			name: "amount equals user limit — no breach",
			input: Input{
				AmountMinor:    3000000,
				UserLimitMinor: 3000000,
			},
			wantScore:    0,
			wantLevel:    "Low",
			wantDecision: "approved",
			wantRules:    0,
		},
		// Amount exceeds the user limit by one paise — EXCEEDS_USER_LIMIT fires.
		{
			name: "amount just exceeds user limit",
			input: Input{
				AmountMinor:    3000001,
				UserLimitMinor: 3000000,
			},
			wantScore:    50,
			wantLevel:    "Medium", // 50 is in the 30–59 band
			wantDecision: "review",
			wantRules:    1,
		},
		// Exceeds user limit AND the global high-amount threshold — both rules fire.
		{
			name: "exceeds user limit and high-amount threshold",
			input: Input{
				AmountMinor:    7000000, // > 5_000_000 global threshold
				UserLimitMinor: 2000000, // per-customer cap
			},
			wantScore:    90, // 50 + 40, capped at 100
			wantLevel:    "High",
			wantDecision: "blocked",
			wantRules:    2,
		},
		// UserLimitMinor = 0 means uncapped — EXCEEDS_USER_LIMIT must NOT fire.
		{
			name: "zero user limit means uncapped",
			input: Input{
				AmountMinor:    9999999,
				UserLimitMinor: 0,
			},
			wantScore:    40, // only HIGH_AMOUNT fires
			wantLevel:    "Medium",
			wantDecision: "review",
			wantRules:    1,
		},
		// All four rules fire at once — score hits 155 before cap → clamped to 100.
		{
			name: "all rules fire — score capped at 100",
			input: Input{
				AmountMinor:         7000000,
				UserLimitMinor:      1000000,
				RecentCount:         5,
				CountryCode:         "US",
				ExpectedCountryCode: "IN",
			},
			wantScore:    100, // 50+40+35+30=155, capped to 100
			wantLevel:    "High",
			wantDecision: "blocked",
			wantRules:    4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Evaluate(tt.input, config)

			if got.RiskScore != tt.wantScore {
				t.Errorf("score = %d, want %d",
					got.RiskScore, tt.wantScore)
			}

			// Verify the human-readable risk level classification.
			if got.RiskLevel != tt.wantLevel {
				t.Errorf("risk_level = %s, want %s",
					got.RiskLevel, tt.wantLevel)
			}

			if got.Decision != tt.wantDecision {
				t.Errorf("decision = %s, want %s",
					got.Decision, tt.wantDecision)
			}

			if len(got.TriggeredRules) != tt.wantRules {
				t.Errorf("rules = %v, want %d rules",
					got.TriggeredRules, tt.wantRules)
			}

			if got.AssessedAt.IsZero() ||
				got.AssessedAt.After(time.Now().Add(time.Second)) {
				t.Error("invalid assessment timestamp")
			}
		})
	}
}
