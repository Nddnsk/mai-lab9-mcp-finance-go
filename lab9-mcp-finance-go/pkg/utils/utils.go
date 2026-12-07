package utils

import (
	"math"
	"strconv"
)

// Round2 округляет число до 2 знаков после запятой
func Round2(value float64) float64 {
	scaled := value * 100
	_, fraction := math.Modf(scaled)
	if math.Abs(fraction) == 0.5 {
		// At a half-cent, use the exact binary value as Python's .2f does.
		// Scaling alone can turn nearby decimal values into false ties.
		rounded, _ := strconv.ParseFloat(strconv.FormatFloat(value, 'f', 2, 64), 64)
		return rounded
	}
	return math.Round(scaled) / 100
}

// IsFinite проверяет, является ли число конечным
func IsFinite(value float64) bool {
	return !math.IsInf(value, 0) && !math.IsNaN(value)
}
