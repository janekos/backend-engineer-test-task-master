package endpoints

import (
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/services"
	"time"

	"gorm.io/gorm"
)

func ScoresByTicket(db *gorm.DB, start time.Time, end time.Time) map[int]map[string]float64 {
	cfg := config.LoadConfig()
	ratingService := services.NewRatingService(db)

	ratings, err := ratingService.GetRatingsByPeriod(start, end)
	if err != nil {
		return make(map[int]map[string]float64)
	}

	ratingCategories, err := ratingService.GetRatingCategories()
	if err != nil {
		return make(map[int]map[string]float64)
	}

	if len(ratingCategories) == 0 || len(ratings) == 0 {
		return make(map[int]map[string]float64)
	}

	ratingCategoryNameMap := make(map[int]string)
	ratingCategoryWeightMap := make(map[int]float64)
	for _, category := range ratingCategories {
		ratingCategoryNameMap[category.ID] = category.Name
		ratingCategoryWeightMap[category.ID] = category.Weight
	}

	result := make(map[int]map[string]float64)
	divisibleMap := make(map[int]map[string]float64)

	for _, rating := range ratings {
		categoryName, nameExists := ratingCategoryNameMap[rating.RatingCategoryID]
		categoryWeight, weightExists := ratingCategoryWeightMap[rating.RatingCategoryID]

		if !nameExists || !weightExists {
			continue
		}

		if _, ok := result[rating.TicketID]; !ok {
			result[rating.TicketID] = make(map[string]float64)
			divisibleMap[rating.TicketID] = make(map[string]float64)
		}

		weightedRating := float64(rating.Rating) * categoryWeight
		maxWeightedRating := categoryWeight * cfg.RatingScaleMaxValue

		result[rating.TicketID][categoryName] += weightedRating
		divisibleMap[rating.TicketID][categoryName] += maxWeightedRating
	}

	for ticketID, categories := range result {
		for category, rating := range categories {
			if divisible := divisibleMap[ticketID][category]; divisible > 0 {
				result[ticketID][category] = rating / divisible
			}
		}
	}

	return result
}
