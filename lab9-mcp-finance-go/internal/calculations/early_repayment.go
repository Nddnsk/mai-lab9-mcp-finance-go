package calculations

import (
	"fmt"
	"math"

	"github.com/cloud-ru/mcp-finance-go/pkg/utils"
)

type EarlyRepaymentSummary struct {
	Mode             string  `json:"mode"`
	RepaymentMonth   int     `json:"repayment_month"`
	ExtraPayment     float64 `json:"extra_payment"`
	OriginalMonths   int     `json:"original_months"`
	NewMonths        int     `json:"new_months"`
	OriginalPayment  float64 `json:"original_payment"`
	NewPayment       float64 `json:"new_payment"`
	OriginalInterest float64 `json:"original_interest"`
	NewInterest      float64 `json:"new_interest"`
	InterestSaved    float64 `json:"interest_saved"`
	TotalPaid        float64 `json:"total_paid"`
}

// EarlyRepayment applies an extra principal payment after the scheduled
// payment in repaymentMonth. It assumes monthly interest and no fees.
func EarlyRepayment(principal, annualRate float64, months, repaymentMonth int, extra float64, mode string) (*CalculationResult, error) {
	if !utils.IsFinite(principal) || utils.Round2(principal) <= 0 ||
		!utils.IsFinite(annualRate) || annualRate < 0 ||
		!utils.IsFinite(extra) || utils.Round2(extra) <= 0 ||
		repaymentMonth < 1 || repaymentMonth >= months {
		return nil, fmt.Errorf("invalid loan or early repayment parameters")
	}
	if mode != "reduce_term" && mode != "reduce_payment" {
		return nil, fmt.Errorf("mode must be reduce_term or reduce_payment")
	}

	baseline, err := AnnuitySchedule(utils.Round2(principal), annualRate, months)
	if err != nil {
		return nil, err
	}
	original := baseline.Summary.(LoanSummary)
	schedule := baseline.Schedule[:repaymentMonth]
	row := &schedule[repaymentMonth-1]
	if row.RemainingPrincipal <= 0 {
		return nil, fmt.Errorf("no principal remains after the scheduled payment")
	}
	applied := math.Min(utils.Round2(extra), row.RemainingPrincipal)
	row.Payment = utils.Round2(row.Payment + applied)
	row.PrincipalComponent = utils.Round2(row.PrincipalComponent + applied)
	row.CumulativePrincipal = utils.Round2(row.CumulativePrincipal + applied)
	balance := utils.Round2(row.RemainingPrincipal - applied)
	row.RemainingPrincipal = balance

	rate := annualRate / 1200
	payment := original.MonthlyPayment
	if balance == 0 {
		payment = 0
	} else if mode == "reduce_payment" {
		payment = balance / float64(months-repaymentMonth)
		if rate != 0 {
			payment = balance * rate / -math.Expm1(-float64(months-repaymentMonth)*math.Log1p(rate))
		}
		payment = utils.Round2(payment)
	}

	cumulativeInterest := row.CumulativeInterest
	cumulativePrincipal := row.CumulativePrincipal
	for month := repaymentMonth + 1; balance > 0 && month <= months; month++ {
		interest := utils.Round2(balance * rate)
		component := math.Min(balance, math.Max(0, utils.Round2(payment-interest)))
		if month == months {
			component = balance
		}
		balance = utils.Round2(balance - component)
		cumulativeInterest = utils.Round2(cumulativeInterest + interest)
		cumulativePrincipal = utils.Round2(cumulativePrincipal + component)
		schedule = append(schedule, ScheduleEntry{
			Month: float64(month), Payment: utils.Round2(component + interest),
			Interest: interest, PrincipalComponent: component, RemainingPrincipal: balance,
			CumulativeInterest: cumulativeInterest, CumulativePrincipal: cumulativePrincipal,
		})
	}
	var totalPaid float64
	for _, entry := range schedule {
		totalPaid += entry.Payment
	}
	return &CalculationResult{
		Summary: EarlyRepaymentSummary{
			Mode: mode, RepaymentMonth: repaymentMonth, ExtraPayment: applied,
			OriginalMonths: months, NewMonths: len(schedule),
			OriginalPayment: original.MonthlyPayment, NewPayment: payment,
			OriginalInterest: original.TotalInterest, NewInterest: cumulativeInterest,
			InterestSaved: utils.Round2(original.TotalInterest - cumulativeInterest),
			TotalPaid:     utils.Round2(totalPaid),
		},
		Schedule: schedule,
	}, nil
}
