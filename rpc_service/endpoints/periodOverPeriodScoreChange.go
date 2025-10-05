package endpoints

import (
	"time"

	"gorm.io/gorm"
)

func PeriodOverPeriodScoreChange(db *gorm.DB, start time.Time, end time.Time) float64 {
	currentPeriod := OverallQualityScore(db, start, end)
	periodLength := -int(end.Sub(start).Hours() / 24)
	previousPeriod := OverallQualityScore(db, start.AddDate(0, 0, periodLength), end.AddDate(0, 0, periodLength))

	return currentPeriod - previousPeriod
}
