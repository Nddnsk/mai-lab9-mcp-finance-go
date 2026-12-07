package calculations

import (
	"math"
	"testing"
)

func TestLoanBoundaries(t *testing.T) {
	for name, calculate := range map[string]func(float64, float64, int) (*CalculationResult, error){
		"annuity": AnnuitySchedule, "differential": DifferentialSchedule,
	} {
		t.Run(name, func(t *testing.T) {
			for _, tt := range []struct {
				principal, rate float64
				months          int
				invalid         bool
			}{
				{.15, 0, 29, false},
				{1200, 1e-14, 12, false},
				{100, 0, 0, true},
				{.001, 12, 12, true},
				{100, math.Inf(1), 12, true},
			} {
				result, err := calculate(tt.principal, tt.rate, tt.months)
				if (err != nil) != tt.invalid {
					t.Fatalf("%+v: %v", tt, err)
				}
				if tt.invalid {
					continue
				}
				last := result.Schedule[len(result.Schedule)-1]
				if last.RemainingPrincipal != 0 || last.CumulativePrincipal != tt.principal {
					t.Fatalf("unexpected final row: %+v", last)
				}
				for _, row := range result.Schedule {
					if row.Payment < 0 || row.Interest < 0 || row.RemainingPrincipal < 0 ||
						math.IsNaN(row.Payment) || math.IsInf(row.Payment, 0) {
						t.Fatalf("invalid row: %+v", row)
					}
				}
			}
		})
	}
}
