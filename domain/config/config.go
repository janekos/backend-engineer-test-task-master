package config

import (
	"fmt"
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
			ServiceGRPCPort:                 getEnv("RATING_SERVICE_GRPC_PORT"),
			DatabasePath:                    getEnv("RATING_SERVICE_DATABASE_PATH"),
			RatingScaleMaxValue:             getEnvFloat64("RATING_SCALE_MAX_VALUE"),
			RatingScaleMinValue:             getEnvFloat64("RATING_SCALE_MIN_VALUE"),
			AggregationWeeklyThresholdHours: getEnvFloat64("AGGREGATION_WEEKLY_THRESHOLD_HOURS"),
			AggregationJobMaxRetries:        getEnvInt("AGGREGATION_JOB_MAX_RETRIES"),
			ScorePercentageMultiplier:       getEnvFloat64("SCORE_PERCENTAGE_MULTIPLIER"),
		}
	})
	return instance
}

func getEnv(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic(fmt.Sprintf("missing env var: %s", key))
	}
	return value
}

func getEnvFloat64(key string) float64 {
	value := getEnv(key)
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil {
		panic(fmt.Sprintf("invalid float for %s: %s", key, value))
	}
	return parsed
}

func getEnvInt(key string) int {
	value := getEnv(key)
	parsed, err := strconv.Atoi(value)
	if err != nil {
		panic(fmt.Sprintf("invalid int for %s: %s", key, value))
	}
	return parsed
}
