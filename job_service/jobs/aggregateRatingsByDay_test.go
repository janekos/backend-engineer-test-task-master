package jobs

import (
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

func TestGetCategoryPercentage(t *testing.T) {
	cfg := testutil.CreateTestConfig()

	tests := []struct {
		name           string
		ratings        []models.Rating
		categoryWeight float64
		expected       float64
		description    string
	}{
		{
			name:           "empty ratings",
			ratings:        []models.Rating{},
			categoryWeight: 0.5,
			expected:       0.0,
			description:    "should return 0 for empty ratings",
		},
		{
			name: "single perfect rating",
			ratings: []models.Rating{
				{Rating: 5.0},
			},
			categoryWeight: 1.0,
			expected:       1.0, // (5.0 * 1.0) / (1 * 5.0) = 1.0
			description:    "should return 1.0 for perfect rating",
		},
		{
			name: "single half rating",
			ratings: []models.Rating{
				{Rating: 2.5},
			},
			categoryWeight: 1.0,
			expected:       0.5, // (2.5 * 1.0) / (1 * 5.0) = 0.5
			description:    "should return 0.5 for half rating",
		},
		{
			name: "multiple ratings same value",
			ratings: []models.Rating{
				{Rating: 4.0},
				{Rating: 4.0},
				{Rating: 4.0},
			},
			categoryWeight: 1.0,
			expected:       0.8, // (4.0 * 3 * 1.0) / (3 * 5.0) = 0.8
			description:    "should handle multiple identical ratings",
		},
		{
			name: "multiple ratings different values",
			ratings: []models.Rating{
				{Rating: 5.0},
				{Rating: 3.0},
				{Rating: 4.0},
			},
			categoryWeight: 1.0,
			expected:       0.8, // ((5.0 + 3.0 + 4.0) * 1.0) / (3 * 5.0) = 12/15 = 0.8
			description:    "should calculate average correctly",
		},
		{
			name: "with category weight",
			ratings: []models.Rating{
				{Rating: 5.0},
				{Rating: 5.0},
			},
			categoryWeight: 0.5,
			expected:       0.5, // (5.0 * 2 * 0.5) / (2 * 5.0) = 5/10 = 0.5
			description:    "should apply category weight correctly",
		},
		{
			name: "minimum ratings",
			ratings: []models.Rating{
				{Rating: 1.0},
				{Rating: 1.0},
			},
			categoryWeight: 1.0,
			expected:       0.2, // (1.0 * 2 * 1.0) / (2 * 5.0) = 2/10 = 0.2
			description:    "should handle minimum ratings",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetCategoryPercentage(tt.ratings, tt.categoryWeight, cfg)
			if !testutil.AlmostEqual(result, tt.expected) {
				t.Errorf("Expected %f, got %f for %s", tt.expected, result, tt.description)
			}
		})
	}
}

func TestGetRatingCategoryMap(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedBasicData(t, db)

	result, err := getRatingCategoryMap(db)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	expectedMap := map[int64]float64{
		1: 0.6,
		2: 0.4,
		3: 0.5,
		4: 0.1, // Includes deleted category
	}

	if len(result) != len(expectedMap) {
		t.Errorf("Expected %d categories, got %d", len(expectedMap), len(result))
	}

	for id, expectedWeight := range expectedMap {
		if weight, exists := result[id]; !exists {
			t.Errorf("Expected category ID %d to exist in result", id)
		} else if !testutil.AlmostEqual(weight, expectedWeight) {
			t.Errorf("Expected weight %f for category %d, got %f", expectedWeight, id, weight)
		}
	}
}

func TestGetRatingCategoryMap_Empty(t *testing.T) {
	db := testutil.SetupTestDB(t)

	result, err := getRatingCategoryMap(db)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(result) != 0 {
		t.Errorf("Expected empty map, got %d entries", len(result))
	}
}

func TestGetLatestAggregateDate(t *testing.T) {
	db := testutil.SetupTestDB(t)

	t.Run("no aggregated data, no ratings", func(t *testing.T) {
		result, err := getLatestAggregateDate(db)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if result != nil {
			t.Errorf("Expected nil result when no data exists, got: %v", result)
		}
	})

	t.Run("no aggregated data, has ratings", func(t *testing.T) {
		// Create a rating
		rating := models.Rating{
			Rating:           4.5,
			CreatedAt:        time.Date(2025, 1, 15, 10, 30, 0, 0, time.UTC),
			TicketID:         1,
			RatingCategoryID: 1,
			ReviewerID:       1,
			RevieweeID:       2,
		}
		if err := db.Create(&rating).Error; err != nil {
			t.Fatalf("Failed to create rating: %v", err)
		}

		result, err := getLatestAggregateDate(db)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if result == nil {
			t.Fatal("Expected non-nil result")
		}

		// Should return the start of day for the min created_at
		expected := time.Date(2025, 1, 15, 0, 0, 0, 0, time.UTC)
		if !result.Equal(expected) {
			t.Errorf("Expected %v, got %v", expected, *result)
		}
	})

	t.Run("has aggregated data", func(t *testing.T) {
		// Clean up previous test data
		db.Exec("DELETE FROM ratings")
		
		// Create an aggregated rating
		aggregate := models.DailyAggregatedRating{
			Time:             time.Date(2025, 1, 20, 0, 0, 0, 0, time.UTC),
			RatingCategoryID: 1,
			RatingsCount:     10,
			Value:            0.85,
			CalculatedAt:     time.Date(2025, 1, 21, 12, 0, 0, 0, time.UTC),
		}
		if err := db.Create(&aggregate).Error; err != nil {
			t.Fatalf("Failed to create aggregated rating: %v", err)
		}

		result, err := getLatestAggregateDate(db)
		if err != nil {
			t.Fatalf("Expected no error, got: %v", err)
		}
		if result == nil {
			t.Fatal("Expected non-nil result")
		}

		// Should return the start of day for the max calculated_at
		expected := time.Date(2025, 1, 21, 0, 0, 0, 0, time.UTC)
		if !result.Equal(expected) {
			t.Errorf("Expected %v, got %v", expected, *result)
		}
	})
}

func TestJobAggregateRatingsByPeriod_NoRatings(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// Should handle case with no ratings gracefully
	err := JobAggregateRatingsByPeriod(db)
	if err != nil {
		t.Errorf("Expected no error for empty database, got: %v", err)
	}
}

func TestJobAggregateRatingsByPeriod_NoCategories(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// Create a rating but no categories
	rating := models.Rating{
		Rating:           4.5,
		CreatedAt:        time.Now(),
		TicketID:         1,
		RatingCategoryID: 1,
		ReviewerID:       1,
		RevieweeID:       2,
	}
	if err := db.Create(&rating).Error; err != nil {
		t.Fatalf("Failed to create rating: %v", err)
	}

	// Should handle case with no rating categories gracefully
	err := JobAggregateRatingsByPeriod(db)
	if err != nil {
		t.Errorf("Expected no error for no categories, got: %v", err)
	}
}

func TestJobAggregateRatingsByPeriod_Integration(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedBasicData(t, db)

	// Create ratings for yesterday (so they'll be picked up by aggregation)
	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	
	ratings := []models.Rating{
		{Rating: 5.0, CreatedAt: yesterday, TicketID: 1, RatingCategoryID: 1, ReviewerID: 1, RevieweeID: 2},
		{Rating: 4.0, CreatedAt: yesterday, TicketID: 2, RatingCategoryID: 1, ReviewerID: 1, RevieweeID: 2},
		{Rating: 3.0, CreatedAt: yesterday, TicketID: 3, RatingCategoryID: 2, ReviewerID: 2, RevieweeID: 1},
	}
	for _, rating := range ratings {
		if err := db.Create(&rating).Error; err != nil {
			t.Fatalf("Failed to create rating: %v", err)
		}
	}

	// Run the aggregation job
	err := JobAggregateRatingsByPeriod(db)
	if err != nil {
		t.Fatalf("Aggregation job failed: %v", err)
	}

	// Verify aggregated ratings were created
	var aggregates []models.DailyAggregatedRating
	if err := db.Find(&aggregates).Error; err != nil {
		t.Fatalf("Failed to fetch aggregated ratings: %v", err)
	}

	if len(aggregates) == 0 {
		t.Error("Expected aggregated ratings to be created")
		return
	}

	// Verify the calculation is correct for category 1
	// Expected: ((5.0 + 4.0) * 0.6) / (2 * 5.0) = 5.4 / 10 = 0.54
	found := false
	for _, agg := range aggregates {
		if agg.RatingCategoryID == 1 {
			found = true
			if agg.RatingsCount != 2 {
				t.Errorf("Expected 2 ratings for category 1, got %d", agg.RatingsCount)
			}
			expected := 0.54
			if !testutil.AlmostEqual(agg.Value, expected) {
				t.Errorf("Expected value %f for category 1, got %f", expected, agg.Value)
			}
		}
	}
	if !found {
		t.Error("Expected aggregated rating for category 1")
	}
}