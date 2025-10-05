package endpoints

import (
	"homework/domain/config"
	"homework/domain/models"
	"time"

	"gorm.io/gorm"
)

type AggregateCategoryResult struct {
	Ratings         int
	DatePercentages map[time.Time]float64
	Score           float64
}

func AggregatedScoresOverPeriod(db *gorm.DB, start time.Time, end time.Time) map[string]AggregateCategoryResult {
	cfg := config.LoadConfig()
	var aggragates []models.DailyAggregatedRating
	db.Where("time >= ? AND time < ?", start, end).Order("time").Find(&aggragates)

	var ratingCategories []models.RatingCategory
	db.Where("deleted_at IS NULL").Find(&ratingCategories)

	if len(ratingCategories) == 0 || len(aggragates) == 0 {
		return make(map[string]AggregateCategoryResult)
	}

	ratingCategoryMap := make(map[int]string)
	for _, category := range ratingCategories {
		ratingCategoryMap[category.ID] = category.Name
	}

	if end.Sub(start).Hours() > cfg.AggregationWeeklyThresholdHours {
		return aggregateWeekly(aggragates, ratingCategoryMap, cfg)
	} else {
		return aggregateDaily(aggragates, ratingCategoryMap, cfg)
	}
}

func aggregateWeekly(aggragates []models.DailyAggregatedRating, ratingCategories map[int]string, cfg *config.Config) map[string]AggregateCategoryResult {
	result := aggregateDaily(aggragates, ratingCategories, cfg)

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

func aggregateDaily(aggragates []models.DailyAggregatedRating, ratingCategories map[int]string, cfg *config.Config) map[string]AggregateCategoryResult {
	result := make(map[string]AggregateCategoryResult)
	scores := make(map[string]float64)

	for _, aggregate := range aggragates {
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

		categoryResult.Ratings += aggregate.RatingsCount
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
