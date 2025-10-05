package jobs

import (
	"fmt"
	"log"
	"math"
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/models"
	"time"

	"gorm.io/gorm"
)

func JobAggregateRatingsByPeriod(db *gorm.DB) error {
	cfg := config.LoadConfig()
	log.Println("JobAggregateRatingsByPeriod: Aggregating ratings by period")

	latestAggregateDate, err := getLatestAggregateDate(db)
	if err != nil {
		return fmt.Errorf("failed to get latest aggregate date: %w", err)
	}

	if latestAggregateDate == nil {
		log.Println("JobAggregateRatingsByPeriod: No ratings to aggregate")
		return nil
	}

	ratingCategories, err := getRatingCategoryMap(db)
	if err != nil {
		return fmt.Errorf("failed to get rating categories: %w", err)
	}

	if len(ratingCategories) == 0 {
		log.Println("JobAggregateRatingsByPeriod: No rating categories to aggregate")
		return nil
	}

	startDate := *latestAggregateDate
	endDate := time.Now()

	ratingsAggregated := 0

	for startDate.Before(endDate) {
		nextDate := startDate.AddDate(0, 0, 1)

		for ratingCategoryId, ratingCategoryWeight := range ratingCategories {
			var ratings []models.Rating
			if err := db.Where("rating_category_id = ? AND created_at >= ? AND created_at < ?", ratingCategoryId, startDate, nextDate).Find(&ratings).Error; err != nil {
				return fmt.Errorf("failed to fetch ratings for category %d: %w", ratingCategoryId, err)
			}

			if len(ratings) > 0 {
				aggregatedRating := models.DailyAggregatedRating{
					Time:             startDate,
					RatingCategoryID: ratingCategoryId,
					RatingsCount:     len(ratings),
					Value:            GetCategoryPercentage(ratings, ratingCategoryWeight, cfg),
					CalculatedAt:     nextDate,
				}

				if err := db.Create(&aggregatedRating).Error; err != nil {
					return fmt.Errorf("failed to create aggregated rating: %w", err)
				}
				ratingsAggregated++
			}
		}

		startDate = nextDate
	}

	log.Println("JobAggregateRatingsByPeriod: Finished aggregating ratings by period. Aggregated", ratingsAggregated, "ratings")

	return nil
}

func GetCategoryPercentage(ratings []models.Rating, categoryWeight float64, cfg *config.Config) float64 {
	if len(ratings) == 0 {
		log.Println("Failed category weight calculation: ratings or rating categories empty")
		return 0
	}

	var ticketScores float64

	for _, rating := range ratings {
		ticketScores += float64(math.Max(cfg.RatingScaleMinValue, math.Min(float64(rating.Rating), cfg.RatingScaleMaxValue))) * categoryWeight
	}

	return ticketScores / float64(len(ratings)*int(cfg.RatingScaleMaxValue))
}

func getRatingCategoryMap(db *gorm.DB) (map[int]float64, error) {
	var ratingCategories []models.RatingCategory
	if err := db.Find(&ratingCategories).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch rating categories: %w", err)
	}

	ratingCategoryMap := make(map[int]float64)
	for _, category := range ratingCategories {
		ratingCategoryMap[category.ID] = category.Weight
	}

	return ratingCategoryMap, nil
}

func getLatestAggregateDate(db *gorm.DB) (*time.Time, error) {
	var result time.Time
	var dbResult *string

	if err := db.Raw("SELECT MAX(calculated_at) FROM aggregated_rating_by_period").Scan(&dbResult).Error; err != nil {
		return nil, fmt.Errorf("failed to query max calculated_at: %w", err)
	}

	if dbResult == nil {
		if err := db.Raw("SELECT MIN(created_at) FROM ratings").Scan(&dbResult).Error; err != nil {
			return nil, fmt.Errorf("failed to query min created_at: %w", err)
		}
	}

	if dbResult == nil {
		return nil, nil
	}

	var err error
	result, err = time.Parse(time.RFC3339, *dbResult+"Z")
	if err != nil {
		result, err = time.Parse("2006-01-02 15:04:05-07:00", *dbResult)
		if err != nil {
			return nil, fmt.Errorf("failed to parse latest aggregate time '%s': %w", *dbResult, err)
		}
	}

	result = time.Date(result.Year(), result.Month(), result.Day(), 0, 0, 0, 0, result.Location())
	return &result, nil
}
