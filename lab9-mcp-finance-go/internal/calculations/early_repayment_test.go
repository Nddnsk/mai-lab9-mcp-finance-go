package calculations

import "testing"

func TestEarlyRepayment(t *testing.T) {
	tests := []struct {
		name, mode             string
		principal, rate, extra float64
		month, newMonths       int
		applied, saved         float64
		wantError              bool
	}{
		{"zero rate, shorter term", "reduce_term", 1200, 0, 250, 1, 10, 250, 0, false},
		{"zero rate, lower payment", "reduce_payment", 1200, 0, 250, 1, 12, 250, 0, false},
		{"full after first payment", "reduce_payment", 1200, 0, 1100, 1, 1, 1100, 0, false},
		{"cap overpayment and save interest", "reduce_term", 1200, 12, 2000, 1, 1, 1105.38, 67.42, false},
		{"round extra to kopecks", "reduce_payment", 1200, 0, 1.235, 11, 12, 1.24, 0, false},
		{"below one kopeck", "reduce_term", 1200, 0, .004, 1, 0, 0, 0, true},
		{"negative rate", "reduce_term", 1200, -1, 1, 1, 0, 0, 0, true},
		{"invalid mode", "term", 1200, 0, 1, 1, 0, 0, 0, true},
		{"last scheduled payment", "reduce_term", 1200, 0, 1, 12, 0, 0, 0, true},
		{"before first scheduled payment", "reduce_term", 1200, 0, 1, 0, 0, 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := EarlyRepayment(tt.principal, tt.rate, 12, tt.month, tt.extra, tt.mode)
			if tt.wantError {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			summary := result.Summary.(EarlyRepaymentSummary)
			if summary.NewMonths != tt.newMonths || summary.ExtraPayment != tt.applied || summary.InterestSaved != tt.saved {
				t.Fatalf("unexpected summary: %+v", summary)
			}
			if last := result.Schedule[len(result.Schedule)-1]; last.RemainingPrincipal != 0 || last.CumulativePrincipal != tt.principal {
				t.Fatalf("unexpected final row: %+v", last)
			}
		})
	}
}
