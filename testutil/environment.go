package testutil

import (
	"os"
	"testing"
)

// SetupTestEnvironment sets up environment variables required for testing
func SetupTestEnvironment() {
	os.Setenv("RATING_SERVICE_GRPC_PORT", "8080")
	os.Setenv("RATING_SERVICE_DATABASE_PATH", ":memory:")
	os.Setenv("RATING_SCALE_MAX_VALUE", "5.0")
	os.Setenv("RATING_SCALE_MIN_VALUE", "1.0")
	os.Setenv("AGGREGATION_WEEKLY_THRESHOLD_HOURS", "168.0")
	os.Setenv("AGGREGATION_JOB_MAX_RETRIES", "3")
	os.Setenv("SCORE_PERCENTAGE_MULTIPLIER", "100.0")
}

// TestMain can be used as a template for test suites that need environment setup
func TestMainTemplate(m *testing.M) int {
	SetupTestEnvironment()
	return m.Run()
}
