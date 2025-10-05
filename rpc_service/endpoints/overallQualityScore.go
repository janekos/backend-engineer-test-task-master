package endpoints

import (
	"context"
	"fmt"
	"log"
	"ticket-scoring-service/domain/services"
	"time"

	"gorm.io/gorm"
)

func OverallQualityScore(ctx context.Context, db *gorm.DB, start time.Time, end time.Time) (float64, error) {
	ratingService := services.NewRatingService(db)

	aggregates, err := ratingService.GetAggregatedRatingsByPeriod(ctx, start, end)
	if err != nil {
		return 0.0, fmt.Errorf("failed to get aggregated ratings: %w", err)
	}

	if len(aggregates) == 0 {
		log.Printf("No aggregated ratings found for period %v to %v", start, end)
		return 0.0, nil
	}

	overallScore := 0.0

	for _, aggregate := range aggregates {
		overallScore += aggregate.Value
	}

	if overallScore == 0 {
		return 0.0, nil
	}

	return overallScore / float64(len(aggregates)), nil
}
