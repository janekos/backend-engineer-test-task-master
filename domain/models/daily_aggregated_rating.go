package models

import (
	"time"
)

type DailyAggregatedRating struct {
	ID               int64     `json:"id" gorm:"primaryKey"`
	Time             time.Time `json:"time" gorm:"type:datetime"`
	RatingCategoryID int       `json:"rating_category_id"`
	RatingsCount     int       `json:"ratings_count"`
	Value            float64   `json:"value"`
	CalculatedAt     time.Time `json:"calculated_at" gorm:"type:datetime"`
}

func (DailyAggregatedRating) TableName() string {
	return "aggregated_rating_by_period"
}
