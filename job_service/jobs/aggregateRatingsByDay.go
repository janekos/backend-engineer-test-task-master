package jobs

import (
	"fmt"
	"log"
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

	// Get all ratings in the period in a single query
	var ratings []models.Rating
	if err := db.Where("created_at >= ? AND created_at < ?", startDate, endDate).Find(&ratings).Error; err != nil {
		return fmt.Errorf("failed to fetch ratings: %w", err)
	}

	if len(ratings) == 0 {
		log.Println("JobAggregateRatingsByPeriod: No new ratings to aggregate")
		return nil
	}

	// Group ratings by date and category
	ratingsByDateAndCategory := make(map[string]map[int64][]models.Rating)

	for _, rating := range ratings {
		dateKey := rating.CreatedAt.Format("2006-01-02")
		if ratingsByDateAndCategory[dateKey] == nil {
			ratingsByDateAndCategory[dateKey] = make(map[int64][]models.Rating)
		}
		ratingsByDateAndCategory[dateKey][rating.RatingCategoryID] = append(
			ratingsByDateAndCategory[dateKey][rating.RatingCategoryID], rating)
	}

	// Batch create aggregated ratings
	var aggregatedRatings []models.DailyAggregatedRating
	ratingsAggregated := 0

	for dateStr, categoriesMap := range ratingsByDateAndCategory {
		date, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			log.Printf("Failed to parse date %s: %v", dateStr, err)
			continue
		}

		for categoryID, categoryRatings := range categoriesMap {
			if categoryWeight, exists := ratingCategories[categoryID]; exists && len(categoryRatings) > 0 {
				aggregatedRating := models.DailyAggregatedRating{
					Time:             date,
					RatingCategoryID: categoryID,
					RatingsCount:     int64(len(categoryRatings)),
					Value:            GetCategoryPercentage(categoryRatings, categoryWeight, cfg),
					CalculatedAt:     time.Now(),
				}
				aggregatedRatings = append(aggregatedRatings, aggregatedRating)
				ratingsAggregated++
			}
		}
	}

	// Batch insert all aggregated ratings
	if len(aggregatedRatings) > 0 {
		if err := db.CreateInBatches(aggregatedRatings, 100).Error; err != nil {
			return fmt.Errorf("failed to create aggregated ratings: %w", err)
		}
	}

	log.Printf("JobAggregateRatingsByPeriod: Finished aggregating ratings by period. Aggregated %d ratings", ratingsAggregated)
	return nil
}

func GetCategoryPercentage(ratings []models.Rating, categoryWeight float64, cfg *config.Config) float64 {
	if len(ratings) == 0 {
		log.Println("Failed category weight calculation: ratings or rating categories empty")
		return 0
	}

	var ticketScores float64

	for _, rating := range ratings {
		ticketScores += rating.Rating * categoryWeight
	}

	return ticketScores / float64(len(ratings)*int(cfg.RatingScaleMaxValue))
}

func getRatingCategoryMap(db *gorm.DB) (map[int64]float64, error) {
	var ratingCategories []models.RatingCategory
	if err := db.Find(&ratingCategories).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch rating categories: %w", err)
	}

	ratingCategoryMap := make(map[int64]float64)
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
