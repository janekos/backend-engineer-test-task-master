package config

import (
	"os"
	"strconv"
	"sync"
)

type Config struct {
	ServiceGRPCPort                 string
	DatabasePath                    string
	RatingScaleMaxValue             float64
	RatingScaleMinValue             float64
	AggregationWeeklyThresholdHours float64
	AggregationJobMaxRetries        int
	ScorePercentageMultiplier       float64
}

var (
	instance *Config
	once     sync.Once
)

func LoadConfig() *Config {
	once.Do(func() {
		instance = &Config{
			ServiceGRPCPort:                 getEnvOrDefault("RATING_SERVICE_GRPC_PORT", "50051"),
			DatabasePath:                    getEnvOrDefault("RATING_SERVICE_DATABASE_PATH", "database.db"),
			RatingScaleMaxValue:             getEnvFloat64OrDefault("RATING_SCALE_MAX_VALUE", 5.0),
			RatingScaleMinValue:             getEnvFloat64OrDefault("RATING_SCALE_MIN_VALUE", 0.0),
			AggregationWeeklyThresholdHours: getEnvFloat64OrDefault("AGGREGATION_WEEKLY_THRESHOLD_HOURS", 720.0),
			AggregationJobMaxRetries:        getEnvIntOrDefault("AGGREGATION_JOB_MAX_RETRIES", 3),
			ScorePercentageMultiplier:       getEnvFloat64OrDefault("SCORE_PERCENTAGE_MULTIPLIER", 100.0),
		}
	})
	return instance
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvFloat64OrDefault(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseFloat(value, 64); err == nil {
			return parsed
		}
	}
	return defaultValue
}

func getEnvIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}
