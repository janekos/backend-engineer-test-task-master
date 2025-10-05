package jobs

import (
	"log"
	"math"
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/models"
	"time"

	"gorm.io/gorm"
)

func JobAggregateRatingsByPeriod(db *gorm.DB) bool {
	cfg := config.LoadConfig()
	log.Println("JobAggregateRatingsByPeriod: Aggregating ratings by period")

	latestAggregateDate := getLatestAggregateDate(db)

	if latestAggregateDate == nil {
		log.Println("JobAggregateRatingsByPeriod: No ratings to aggregate")
		return true
	}

	ratingCategories := getRatingCategoryMap(db)

	if len(ratingCategories) == 0 {
		log.Println("JobAggregateRatingsByPeriod: No rating categories to aggregate")
		return true
	}

	startDate := *latestAggregateDate
	endDate := time.Now()

	ratingsAggregated := 0

	for startDate.Before(endDate) {
		nextDate := startDate.AddDate(0, 0, 1)

		for ratingCategoryId, ratingCategoryWeight := range ratingCategories {
			var ratings []models.Rating
			db.Where("rating_category_id = ? AND created_at >= ? AND created_at < ?", ratingCategoryId, startDate, nextDate).Find(&ratings)

			if len(ratings) > 0 {
				aggregatedRating := models.DailyAggregatedRating{
					Time:             startDate,
					RatingCategoryID: ratingCategoryId,
					RatingsCount:     len(ratings),
					Value:            GetCategoryPercentage(ratings, ratingCategoryWeight, cfg),
					CalculatedAt:     nextDate,
				}

				db.Create(&aggregatedRating)
				ratingsAggregated++
			}
		}

		startDate = nextDate
	}

	log.Println("JobAggregateRatingsByPeriod: Finished aggregating ratings by period. Aggregated", ratingsAggregated, "ratings")

	return true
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

func getRatingCategoryMap(db *gorm.DB) map[int]float64 {
	var ratingCategories []models.RatingCategory
	db.Find(&ratingCategories)

	ratingCategoryMap := make(map[int]float64)
	for _, category := range ratingCategories {
		ratingCategoryMap[category.ID] = category.Weight
	}

	return ratingCategoryMap
}

func getLatestAggregateDate(db *gorm.DB) *time.Time {
	var result time.Time
	var dbResult *string

	db.Raw("SELECT MAX(calculated_at) FROM aggregated_rating_by_period").Scan(&dbResult)

	if dbResult == nil {
		db.Raw("SELECT MIN(created_at) FROM ratings").Scan(&dbResult)
	}

	if dbResult == nil {
		return nil
	}

	result, err := time.Parse(time.RFC3339, *dbResult+"Z")
	if err != nil {
		result, err = time.Parse("2006-01-02 15:04:05-07:00", *dbResult)
		if err != nil {
			log.Println("Failed to get latest aggregate time:", err)
			return nil
		}
	}

	result = time.Date(result.Year(), result.Month(), result.Day(), 0, 0, 0, 0, result.Location())
	return &result
}
