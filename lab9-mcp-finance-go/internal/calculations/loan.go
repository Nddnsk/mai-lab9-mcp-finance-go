package calculations

import (
	"fmt"
	"math"

	"github.com/cloud-ru/mcp-finance-go/pkg/utils"
)

func validateLoan(principal, annualRate float64, months int) error {
	if !utils.IsFinite(principal) || utils.Round2(principal) <= 0 ||
		!utils.IsFinite(annualRate) || annualRate < 0 || months < 1 {
		return fmt.Errorf("invalid principal, interest rate, or loan term")
	}
	return nil
}

func annuityPayment(principal, rate float64, months int) float64 {
	if rate == 0 {
		return principal / float64(months)
	}
	return principal * (rate / -math.Expm1(-float64(months)*math.Log1p(rate)))
}
