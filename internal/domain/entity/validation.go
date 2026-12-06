package entity

import "math"

const (
	measuredScale    = 100
	maxMeasuredCents = 10_000_000_000 - 1
	MaxMeasuredValue = float64(maxMeasuredCents) / measuredScale
)

func IsValidMeasuredValue(value float64) bool {
	return value >= 0 && value <= MaxMeasuredValue &&
		math.Round(value*measuredScale)/measuredScale == value
}

func IsValidPagination(page, limit int) bool {
	return page > 0 && limit > 0 && page-1 <= math.MaxInt/limit
}
