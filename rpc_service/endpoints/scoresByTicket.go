package endpoints

import (
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/models"
	"time"

	"gorm.io/gorm"
)

func ScoresByTicket(db *gorm.DB, start time.Time, end time.Time) map[int]map[string]float64 {
	cfg := config.LoadConfig()
	var ratings []models.Rating
	db.Where("created_at >= ? AND created_at < ?", start, end).Order("created_at").Find(&ratings)

	var ratingCategories []models.RatingCategory
	db.Where("deleted_at IS NULL").Find(&ratingCategories)

	if len(ratingCategories) == 0 || len(ratings) == 0 {
		return make(map[int]map[string]float64)
	}

	ratingCategoryNameMap := make(map[int]string)
	for _, category := range ratingCategories {
		ratingCategoryNameMap[category.ID] = category.Name
	}

	ratingCategoryWeightMap := make(map[int]float64)
	for _, category := range ratingCategories {
		ratingCategoryWeightMap[category.ID] = category.Weight
	}

	result := make(map[int]map[string]float64)
	divisibleMap := make(map[int]map[string]float64)

	for _, rating := range ratings {
		if _, ok := result[rating.TicketID]; !ok {
			result[rating.TicketID] = make(map[string]float64)
			divisibleMap[rating.TicketID] = make(map[string]float64)
		}

		if _, ok := ratingCategoryNameMap[rating.RatingCategoryID]; !ok {
			continue
		}

		result[rating.TicketID][ratingCategoryNameMap[rating.RatingCategoryID]] += float64(rating.Rating) * ratingCategoryWeightMap[rating.RatingCategoryID]
		divisibleMap[rating.TicketID][ratingCategoryNameMap[rating.RatingCategoryID]] += ratingCategoryWeightMap[rating.RatingCategoryID] * cfg.RatingScaleMaxValue
	}

	for ticketID, categories := range result {
		for category, rating := range categories {
			result[ticketID][category] = rating / divisibleMap[ticketID][category]
		}
	}

	return result
}
