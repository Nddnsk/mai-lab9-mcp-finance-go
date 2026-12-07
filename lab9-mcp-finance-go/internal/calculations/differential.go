package calculations

import (
	"math"

	"github.com/cloud-ru/mcp-finance-go/pkg/utils"
)

// DifferentialSchedule рассчитывает график дифференцированного кредита
func DifferentialSchedule(principal, annualRatePercent float64, months int) (*CalculationResult, error) {
	if err := validateLoan(principal, annualRatePercent, months); err != nil {
		return nil, err
	}
	P := utils.Round2(principal)
	n := months
	r := annualRatePercent / 100.0 / 12.0

	principalComponentRaw := P / float64(n)
	remaining := P
	cumI := 0.0
	cumP := 0.0
	schedule := make([]ScheduleEntry, 0, n)

	totalPaid := 0.0
	var firstPayment, lastPayment float64

	for m := 1; m <= n; m++ {
		interest := remaining * r
		var principalComponent float64
		if m < n {
			principalComponent = math.Min(principalComponentRaw, remaining)
		} else {
			principalComponent = remaining
		}
		payment := principalComponent + interest

		interest = utils.Round2(interest)
		principalComponent = utils.Round2(principalComponent)
		payment = utils.Round2(payment)

		remaining = utils.Round2(remaining - principalComponent)
		cumI = utils.Round2(cumI + interest)
		cumP = utils.Round2(cumP + principalComponent)
		totalPaid = utils.Round2(totalPaid + payment)

		if m == 1 {
			firstPayment = payment
		}
		if m == n {
			lastPayment = payment
		}

		schedule = append(schedule, ScheduleEntry{
			Month:               float64(m),
			Payment:             payment,
			Interest:            interest,
			PrincipalComponent:  principalComponent,
			RemainingPrincipal:  remaining,
			CumulativeInterest:  cumI,
			CumulativePrincipal: cumP,
		})
	}

	summary := LoanSummary{
		Principal:         utils.Round2(P),
		AnnualRatePercent: utils.Round2(annualRatePercent),
		Months:            float64(n),
		FirstMonthPayment: firstPayment,
		LastMonthPayment:  lastPayment,
		TotalPaid:         totalPaid,
		TotalInterest:     cumI,
	}

	return &CalculationResult{
		Summary:  summary,
		Schedule: schedule,
	}, nil
}
