package tools

import (
	"context"
	"fmt"

	"github.com/cloud-ru/mcp-finance-go/internal/calculations"
	"github.com/cloud-ru/mcp-finance-go/internal/config"
	"github.com/cloud-ru/mcp-finance-go/internal/metrics"
	"github.com/cloud-ru/mcp-finance-go/internal/validators"
	"go.opentelemetry.io/otel/trace"
)

func EarlyRepaymentHandler(cfg *config.Config, tracer trace.Tracer) ToolHandler {
	const name = "early_repayment"
	return func(ctx context.Context, args map[string]interface{}) (result interface{}, err error) {
		_, span := tracer.Start(ctx, name)
		defer span.End()
		metrics.APICalls.WithLabelValues("mcp", name, "started").Inc()
		defer func() {
			if err != nil {
				span.RecordError(err)
				metrics.APICalls.WithLabelValues("mcp", name, "error").Inc()
				metrics.ToolCalls.WithLabelValues(name, "validation_error").Inc()
				metrics.CalculationErrors.WithLabelValues(name, "validation").Inc()
				return
			}
			metrics.APICalls.WithLabelValues("mcp", name, "success").Inc()
			metrics.ToolCalls.WithLabelValues(name, "success").Inc()
		}()

		principal, principalOK := args["principal"].(float64)
		rate, rateOK := args["annual_rate_percent"].(float64)
		months, monthsOK := args["months"].(float64)
		repaymentMonth, repaymentMonthOK := args["repayment_month"].(float64)
		extra, extraOK := args["extra_payment"].(float64)
		mode, modeOK := args["mode"].(string)
		if !principalOK || !rateOK || !monthsOK || !repaymentMonthOK || !extraOK || !modeOK {
			return nil, fmt.Errorf("invalid early repayment argument types")
		}
		if err := validators.CheckPrincipal(cfg, principal); err != nil {
			return nil, err
		}
		if err := validators.CheckRate(cfg, rate); err != nil {
			return nil, err
		}
		if months != float64(int(months)) || repaymentMonth != float64(int(repaymentMonth)) {
			return nil, fmt.Errorf("months and repayment_month must be integers")
		}
		if err := validators.CheckMonths(cfg, int(months)); err != nil {
			return nil, err
		}
		if err := validators.CheckPrincipal(cfg, extra); err != nil {
			return nil, fmt.Errorf("extra_payment: %w", err)
		}
		return calculations.EarlyRepayment(principal, rate, int(months), int(repaymentMonth), extra, mode)
	}
}
