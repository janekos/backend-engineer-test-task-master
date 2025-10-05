package endpoints

import (
	"context"
	"os"
	"testing"
	"ticket-scoring-service/domain/models"
	"ticket-scoring-service/testutil"
	"time"
)

func TestMain(m *testing.M) {
	testutil.SetupTestEnvironment()
	code := m.Run()
	os.Exit(code)
}

func TestAggregatedScoresOverPeriod_Daily(t *testing.T) {
	db := testutil.SetupTestDB(t)
	
	// Create test data for daily aggregation
	categories := []models.RatingCategory{
		{ID: 1, Name: "Quality", Weight: 0.6},
		{ID: 2, Name: "Speed", Weight: 0.4},
	}
	
	for _, category := range categories {
		if err := db.Create(&category).Error; err != nil {
			t.Fatalf("Failed to seed rating category: %v", err)
		}
	}

	now := time.Now()
	aggregates := []models.DailyAggregatedRating{
		{ID: 1, Time: now.AddDate(0, 0, -3), RatingCategoryID: 1, RatingsCount: 10, Value: 0.85, CalculatedAt: now},
		{ID: 2, Time: now.AddDate(0, 0, -3), RatingCategoryID: 2, RatingsCount: 8, Value: 0.76, CalculatedAt: now},
		{ID: 3, Time: now.AddDate(0, 0, -2), RatingCategoryID: 1, RatingsCount: 12, Value: 0.90, CalculatedAt: now},
		{ID: 4, Time: now.AddDate(0, 0, -1), RatingCategoryID: 2, RatingsCount: 5, Value: 0.70, CalculatedAt: now},
	}

	for _, aggregate := range aggregates {
		if err := db.Create(&aggregate).Error; err != nil {
			t.Fatalf("Failed to seed aggregated rating: %v", err)
		}
	}

	start := now.AddDate(0, 0, -4)
	end := now.AddDate(0, 0, 0)

	ctx := context.Background()
	result, err := AggregatedScoresOverPeriod(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 categories, got %d", len(result))
	}

	// Check Quality category
	qualityResult, exists := result["Quality"]
	if !exists {
		t.Fatal("Expected Quality category in results")
	}

	expectedQualityRatings := 22 // 10 + 12
	if qualityResult.Ratings != expectedQualityRatings {
		t.Errorf("Expected %d ratings for Quality, got %d", expectedQualityRatings, qualityResult.Ratings)
	}

	// Quality score should be average of 0.85 and 0.90, multiplied by 100 = (0.85 + 0.90) / 2 * 100 = 87.5
	expectedQualityScore := (0.85 + 0.90) / 2 * 100
	if !testutil.AlmostEqual(qualityResult.Score, expectedQualityScore) {
		t.Errorf("Expected Quality score %f, got %f", expectedQualityScore, qualityResult.Score)
	}

	// Check Speed category
	speedResult, exists := result["Speed"]
	if !exists {
		t.Fatal("Expected Speed category in results")
	}

	expectedSpeedRatings := 13 // 8 + 5
	if speedResult.Ratings != expectedSpeedRatings {
		t.Errorf("Expected %d ratings for Speed, got %d", expectedSpeedRatings, speedResult.Ratings)
	}

	// Speed score should be average of 0.76 and 0.70, multiplied by 100 = (0.76 + 0.70) / 2 * 100 = 73.0
	expectedSpeedScore := (0.76 + 0.70) / 2 * 100
	if !testutil.AlmostEqual(speedResult.Score, expectedSpeedScore) {
		t.Errorf("Expected Speed score %f, got %f", expectedSpeedScore, speedResult.Score)
	}
}

func TestAggregatedScoresOverPeriod_Weekly(t *testing.T) {
	db := testutil.SetupTestDB(t)
	
	// Create test data for weekly aggregation (long period)
	categories := []models.RatingCategory{
		{ID: 1, Name: "Quality", Weight: 0.6},
		{ID: 2, Name: "Speed", Weight: 0.4},
	}
	
	for _, category := range categories {
		if err := db.Create(&category).Error; err != nil {
			t.Fatalf("Failed to seed rating category: %v", err)
		}
	}

	now := time.Now()
	// Create aggregates spread over multiple weeks
	aggregates := []models.DailyAggregatedRating{
		{ID: 1, Time: now.AddDate(0, 0, -21), RatingCategoryID: 1, RatingsCount: 10, Value: 0.80, CalculatedAt: now},
		{ID: 2, Time: now.AddDate(0, 0, -20), RatingCategoryID: 1, RatingsCount: 8, Value: 0.85, CalculatedAt: now},
		{ID: 3, Time: now.AddDate(0, 0, -19), RatingCategoryID: 2, RatingsCount: 12, Value: 0.75, CalculatedAt: now},
		{ID: 4, Time: now.AddDate(0, 0, -14), RatingCategoryID: 1, RatingsCount: 15, Value: 0.90, CalculatedAt: now},
		{ID: 5, Time: now.AddDate(0, 0, -13), RatingCategoryID: 2, RatingsCount: 6, Value: 0.70, CalculatedAt: now},
		{ID: 6, Time: now.AddDate(0, 0, -7), RatingCategoryID: 1, RatingsCount: 20, Value: 0.95, CalculatedAt: now},
		{ID: 7, Time: now.AddDate(0, 0, -6), RatingCategoryID: 2, RatingsCount: 18, Value: 0.80, CalculatedAt: now},
	}

	for _, aggregate := range aggregates {
		if err := db.Create(&aggregate).Error; err != nil {
			t.Fatalf("Failed to seed aggregated rating: %v", err)
		}
	}

	start := now.AddDate(0, 0, -22) // 3+ weeks ago
	end := now.AddDate(0, 0, -5)    // 5 days ago

	ctx := context.Background()
	result, err := AggregatedScoresOverPeriod(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(result) != 2 {
		t.Errorf("Expected 2 categories, got %d", len(result))
	}

	// For weekly aggregation, results should be grouped by week
	qualityResult, exists := result["Quality"]
	if !exists {
		t.Fatal("Expected Quality category in results")
	}

	// Should have weekly percentages instead of daily
	if len(qualityResult.DatePercentages) > 3 {
		t.Errorf("Expected weekly aggregation to reduce date entries, got %d entries", len(qualityResult.DatePercentages))
	}
}

func TestAggregatedScoresOverPeriod_NoData(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedBasicData(t, db)

	// Query for a period with no data
	now := time.Now()
	start := now.AddDate(0, 0, -30)
	end := now.AddDate(0, 0, -20)

	ctx := context.Background()
	result, err := AggregatedScoresOverPeriod(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected empty result for empty period, got %d entries", len(result))
	}
}

func TestAggregatedScoresOverPeriod_NoCategories(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// Create aggregates without categories
	now := time.Now()
	aggregates := []models.DailyAggregatedRating{
		{ID: 1, Time: now.AddDate(0, 0, -3), RatingCategoryID: 1, RatingsCount: 10, Value: 0.85, CalculatedAt: now},
	}

	for _, aggregate := range aggregates {
		if err := db.Create(&aggregate).Error; err != nil {
			t.Fatalf("Failed to seed aggregated rating: %v", err)
		}
	}

	start := now.AddDate(0, 0, -4)
	end := now.AddDate(0, 0, 0)

	ctx := context.Background()
	result, err := AggregatedScoresOverPeriod(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected empty result when no categories exist, got %d entries", len(result))
	}
}

func TestAggregatedScoresOverPeriod_NoAggregates(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedBasicData(t, db)

	now := time.Now()
	start := now.AddDate(0, 0, -4)
	end := now.AddDate(0, 0, 0)

	ctx := context.Background()
	result, err := AggregatedScoresOverPeriod(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected empty result when no aggregated data exists, got %d entries", len(result))
	}
}