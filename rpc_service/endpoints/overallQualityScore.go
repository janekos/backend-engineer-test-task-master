package endpoints

import (
	"homework/domain/models"
	"time"

	"gorm.io/gorm"
)

func OverallQualityScore(db *gorm.DB, start time.Time, end time.Time) float64 {
	var aggragates []models.DailyAggregatedRating
	db.Where("time >= ? AND time < ?", start, end).Find(&aggragates)

	if len(aggragates) == 0 {
		return 0.0
	}

	overallScore := 0.0

	for _, aggregate := range aggragates {
		overallScore += aggregate.Value
	}

	if overallScore == 0 {
		return 0.0
	}

	return overallScore / float64(len(aggragates))
}
