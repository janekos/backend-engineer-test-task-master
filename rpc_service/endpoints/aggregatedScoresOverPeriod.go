package endpoints

import (
	"context"
	"fmt"
	"log"
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/models"
	"ticket-scoring-service/domain/services"
	"time"

	"gorm.io/gorm"
)

type AggregateCategoryResult struct {
	Ratings         int
	DatePercentages map[time.Time]float64
	Score           float64
}

func AggregatedScoresOverPeriod(ctx context.Context, db *gorm.DB, start time.Time, end time.Time) (map[string]AggregateCategoryResult, error) {
	cfg := config.LoadConfig()
	ratingService := services.NewRatingService(db)

	aggregates, err := ratingService.GetAggregatedRatingsByPeriod(ctx, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get aggregated ratings: %w", err)
	}

	ratingCategories, err := ratingService.GetRatingCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get rating categories: %w", err)
	}

	if len(ratingCategories) == 0 || len(aggregates) == 0 {
		log.Printf("No data found for period %v to %v", start, end)
		return make(map[string]AggregateCategoryResult), nil
	}

	ratingCategoryMap := make(map[int64]string)
	for _, category := range ratingCategories {
		ratingCategoryMap[category.ID] = category.Name
	}

	if end.Sub(start).Hours() > cfg.AggregationWeeklyThresholdHours {
		result := aggregateWeekly(aggregates, ratingCategoryMap, cfg)
		return result, nil
	} else {
		result := aggregateDaily(aggregates, ratingCategoryMap, cfg)
		return result, nil
	}
}

func aggregateWeekly(aggregates []models.DailyAggregatedRating, ratingCategories map[int64]string, cfg *config.Config) map[string]AggregateCategoryResult {
	result := aggregateDaily(aggregates, ratingCategories, cfg)

	for _, category := range ratingCategories {
		categoryResult, ok := result[category]
		if !ok {
			continue
		}

		weeklyRatings := make(map[time.Time]float64)
		weeklyRatingsCount := make(map[time.Time]int)

		for date, percentage := range categoryResult.DatePercentages {
			weekStart := date.AddDate(0, 0, -int(date.Weekday()))
			weeklyRatings[weekStart] += percentage
			weeklyRatingsCount[weekStart]++
		}

		for date, percentage := range weeklyRatings {
			percentage /= float64(weeklyRatingsCount[date])
			weeklyRatings[date] = percentage
		}

		categoryResult.DatePercentages = weeklyRatings
		result[category] = categoryResult
	}

	return result
}

func aggregateDaily(aggregates []models.DailyAggregatedRating, ratingCategories map[int64]string, cfg *config.Config) map[string]AggregateCategoryResult {
	result := make(map[string]AggregateCategoryResult)
	scores := make(map[string]float64)

	for _, aggregate := range aggregates {
		category, exists := ratingCategories[aggregate.RatingCategoryID]
		if !exists {
			continue
		}

		categoryResult, ok := result[category]
		if !ok {
			categoryResult = AggregateCategoryResult{
				Ratings:         0,
				DatePercentages: make(map[time.Time]float64),
				Score:           0.0,
			}
		}

		categoryResult.Ratings += int(aggregate.RatingsCount)
		categoryResult.DatePercentages[aggregate.Time] = aggregate.Value * cfg.ScorePercentageMultiplier
		result[category] = categoryResult
		scores[category] += aggregate.Value
	}

	for category, aggregate := range result {
		aggregate.Score = (scores[category] / float64(len(aggregate.DatePercentages))) * cfg.ScorePercentageMultiplier
		result[category] = aggregate
	}

	return result
}
