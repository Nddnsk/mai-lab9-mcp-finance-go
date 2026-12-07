package calculations

import "testing"

type testBalanceCap float64

func (cap testBalanceCap) BalanceCap() float64 { return float64(cap) }

func TestDepositAndInvestment(t *testing.T) {
	for _, tt := range []struct {
		name      string
		rate      float64
		beginning bool
		want      float64
		interest  float64
	}{
		{"regular contribution at start", 12, true, 1223.11, 23.11},
		{"regular contribution at end", 12, false, 1221.10, 21.10},
		{"zero rate", 0, true, 1200, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result, err := InvestmentCalculator(testBalanceCap(2000), 1000, tt.rate, 2, 100, tt.beginning)
			if err != nil {
				t.Fatal(err)
			}
			if result.Summary.FinalBalance != tt.want || result.Summary.TotalInterest != tt.interest ||
				result.Summary.TotalInvested != 1200 || result.GrowthMetrics.CapitalGain != tt.interest ||
				result.Schedule[1].EndingBalance != tt.want {
				t.Fatalf("unexpected investment result: %+v", result)
			}
		})
	}
	if _, err := DepositSchedule(testBalanceCap(1200), 1000, 12, 2, 100, true); err == nil {
		t.Fatal("expected balance cap error")
	}
}
