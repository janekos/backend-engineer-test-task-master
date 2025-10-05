package testutil

import (
	"math"
	"ticket-scoring-service/domain/config"
)

const FloatTolerance = 1e-6

// AlmostEqual checks if two floats are approximately equal within tolerance
func AlmostEqual(a, b float64) bool {
	return math.Abs(a-b) < FloatTolerance
}

// CreateTestConfig creates a test configuration with standard values
func CreateTestConfig() *config.Config {
	return &config.Config{
		RatingScaleMaxValue:             5.0,
		RatingScaleMinValue:             1.0,
		AggregationWeeklyThresholdHours: 168.0, // 7 days
		AggregationJobMaxRetries:        3,
		ScorePercentageMultiplier:       100.0,
		ServiceGRPCPort:                 "8080",
		DatabasePath:                    ":memory:",
	}
}
