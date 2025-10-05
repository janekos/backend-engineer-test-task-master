package endpoints

import (
	"context"
	"fmt"
	"log"
	"ticket-scoring-service/domain/config"
	"ticket-scoring-service/domain/services"
	"time"

	"gorm.io/gorm"
)

func ScoresByTicket(ctx context.Context, db *gorm.DB, start time.Time, end time.Time) (map[int64]map[string]float64, error) {
	cfg := config.LoadConfig()
	ratingService := services.NewRatingService(db)

	ratings, err := ratingService.GetRatingsByPeriod(ctx, start, end)
	if err != nil {
		return nil, fmt.Errorf("failed to get ratings by period: %w", err)
	}

	ratingCategories, err := ratingService.GetRatingCategories(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get rating categories: %w", err)
	}

	if len(ratingCategories) == 0 || len(ratings) == 0 {
		log.Printf("No data found for period %v to %v", start, end)
		return make(map[int64]map[string]float64), nil
	}

	ratingCategoryNameMap := make(map[int64]string)
	ratingCategoryWeightMap := make(map[int64]float64)
	for _, category := range ratingCategories {
		ratingCategoryNameMap[category.ID] = category.Name
		ratingCategoryWeightMap[category.ID] = category.Weight
	}

	result := make(map[int64]map[string]float64)
	divisibleMap := make(map[int64]map[string]float64)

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

		weightedRating := rating.Rating * categoryWeight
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

	return result, nil
}
