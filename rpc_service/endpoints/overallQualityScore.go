package endpoints

import (
	"ticket-scoring-service/domain/services"
	"time"

	"gorm.io/gorm"
)

func OverallQualityScore(db *gorm.DB, start time.Time, end time.Time) float64 {
	ratingService := services.NewRatingService(db)

	aggregates, err := ratingService.GetAggregatedRatingsByPeriod(start, end)
	if err != nil {
		return 0.0
	}

	if len(aggregates) == 0 {
		return 0.0
	}

	overallScore := 0.0

	for _, aggregate := range aggregates {
		overallScore += aggregate.Value
	}

	if overallScore == 0 {
		return 0.0
	}

	return overallScore / float64(len(aggregates))
}
