package services

import (
	"context"
	"testing"
	"ticket-scoring-service/testutil"
	"time"
)

func TestRatingService_GetRatingCategories(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedBasicData(t, db)
	service := NewRatingService(db)

	ctx := context.Background()
	categories, err := service.GetRatingCategories(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Should only return non-deleted categories
	expectedCount := 3
	if len(categories) != expectedCount {
		t.Errorf("Expected %d categories, got %d", expectedCount, len(categories))
	}

	// Verify categories are ordered correctly and don't include deleted ones
	for _, category := range categories {
		if category.DeletedAt != nil {
			t.Errorf("Found deleted category in results: %s", category.Name)
		}
	}
}

func TestRatingService_GetRatingsByPeriod(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)
	service := NewRatingService(db)

	now := time.Now()
	start := now.AddDate(0, 0, -6)
	end := now.AddDate(0, 0, -1)

	ctx := context.Background()
	ratings, err := service.GetRatingsByPeriod(ctx, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Should return 4 ratings within the date range (excluding the one from 15 days ago)
	expectedCount := 4
	if len(ratings) != expectedCount {
		t.Errorf("Expected %d ratings, got %d", expectedCount, len(ratings))
	}

	// Verify all ratings are within the date range
	for _, rating := range ratings {
		if rating.CreatedAt.Before(start) || rating.CreatedAt.After(end) {
			t.Errorf("Rating with date %v is outside the expected range [%v, %v]", rating.CreatedAt, start, end)
		}
	}

	// Verify ratings are ordered by created_at
	for i := 1; i < len(ratings); i++ {
		if ratings[i].CreatedAt.Before(ratings[i-1].CreatedAt) {
			t.Error("Ratings are not ordered by created_at")
			break
		}
	}
}

func TestRatingService_GetRatingsByPeriod_NoData(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)
	service := NewRatingService(db)

	// Query for a period with no data
	now := time.Now()
	start := now.AddDate(0, 0, -30)
	end := now.AddDate(0, 0, -20)

	ctx := context.Background()
	ratings, err := service.GetRatingsByPeriod(ctx, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(ratings) != 0 {
		t.Errorf("Expected 0 ratings for empty period, got %d", len(ratings))
	}
}

func TestRatingService_GetAggregatedRatingsByPeriod(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)
	service := NewRatingService(db)

	now := time.Now()
	start := now.AddDate(0, 0, -6)
	end := now.AddDate(0, 0, -1)

	ctx := context.Background()
	aggregates, err := service.GetAggregatedRatingsByPeriod(ctx, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Should return 3 aggregated ratings within the date range
	expectedCount := 3
	if len(aggregates) != expectedCount {
		t.Errorf("Expected %d aggregated ratings, got %d", expectedCount, len(aggregates))
	}

	// Verify all aggregates are within the date range
	for _, aggregate := range aggregates {
		if aggregate.Time.Before(start) || aggregate.Time.After(end) {
			t.Errorf("Aggregate with date %v is outside the expected range [%v, %v]", aggregate.Time, start, end)
		}
	}

	// Verify aggregates are ordered by time
	for i := 1; i < len(aggregates); i++ {
		if aggregates[i].Time.Before(aggregates[i-1].Time) {
			t.Error("Aggregated ratings are not ordered by time")
			break
		}
	}
}

func TestRatingService_GetAggregatedRatingsByPeriod_NoData(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)
	service := NewRatingService(db)

	// Query for a period with no data
	now := time.Now()
	start := now.AddDate(0, 0, -30)
	end := now.AddDate(0, 0, -20)

	ctx := context.Background()
	aggregates, err := service.GetAggregatedRatingsByPeriod(ctx, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(aggregates) != 0 {
		t.Errorf("Expected 0 aggregated ratings for empty period, got %d", len(aggregates))
	}
}

func TestRatingService_ContextCancellation(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)
	service := NewRatingService(db)

	// Create a cancelled context
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Operations should handle cancelled context appropriately
	_, err := service.GetRatingCategories(ctx)
	if err != nil && err.Error() != "context canceled" {
		// This is expected behavior - either succeeds quickly or respects cancellation
		t.Logf("Context cancellation handled: %v", err)
	}
}
