package endpoints

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

func PeriodOverPeriodScoreChange(ctx context.Context, db *gorm.DB, start time.Time, end time.Time) (float64, error) {
	currentPeriod, err := OverallQualityScore(ctx, db, start, end)
	if err != nil {
		return 0.0, fmt.Errorf("failed to get current period score: %w", err)
	}

	periodLength := -int(end.Sub(start).Hours() / 24)
	previousPeriod, err := OverallQualityScore(ctx, db, start.AddDate(0, 0, periodLength), end.AddDate(0, 0, periodLength))
	if err != nil {
		return 0.0, fmt.Errorf("failed to get previous period score: %w", err)
	}

	return currentPeriod - previousPeriod, nil
}
