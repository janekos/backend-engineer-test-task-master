package services

import (
	"context"
	"fmt"
	"ticket-scoring-service/domain/models"
	"time"

	"gorm.io/gorm"
)

type RatingService struct {
	db *gorm.DB
}

func NewRatingService(db *gorm.DB) *RatingService {
	return &RatingService{db: db}
}

func (rs *RatingService) GetRatingCategories(ctx context.Context) ([]models.RatingCategory, error) {
	var categories []models.RatingCategory
	if err := rs.db.WithContext(ctx).Where("deleted_at IS NULL").Find(&categories).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch rating categories: %w", err)
	}
	return categories, nil
}

func (rs *RatingService) GetRatingsByPeriod(ctx context.Context, start, end time.Time) ([]models.Rating, error) {
	var ratings []models.Rating
	if err := rs.db.WithContext(ctx).Preload("RatingCategory").
		Where("created_at >= ? AND created_at < ?", start, end).
		Order("created_at").
		Find(&ratings).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch ratings: %w", err)
	}
	return ratings, nil
}

func (rs *RatingService) GetAggregatedRatingsByPeriod(ctx context.Context, start, end time.Time) ([]models.DailyAggregatedRating, error) {
	var aggregates []models.DailyAggregatedRating
	if err := rs.db.WithContext(ctx).Where("time >= ? AND time < ?", start, end).
		Order("time").
		Find(&aggregates).Error; err != nil {
		return nil, fmt.Errorf("failed to fetch aggregated ratings: %w", err)
	}
	return aggregates, nil
}
