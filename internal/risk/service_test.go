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
		wantDecision string
		wantRules    int
	}{
		{
			name: "low risk",
			input: Input{
				AmountMinor: 50000,
			},
			wantScore:    0,
			wantDecision: "approved",
			wantRules:    0,
		},
		{
			name: "high amount",
			input: Input{
				AmountMinor: 6000000,
			},
			wantScore:    40,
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
			wantDecision: "review",
			wantRules:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Evaluate(tt.input, config)

			if got.RiskScore != tt.wantScore {
				t.Errorf("score = %d, want %d",
					got.RiskScore, tt.wantScore)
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
