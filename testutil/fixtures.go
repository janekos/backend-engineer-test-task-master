package testutil

import (
	"testing"
	"ticket-scoring-service/domain/models"
	"time"

	"gorm.io/gorm"
)

// TestData holds common test data
type TestData struct {
	Categories []models.RatingCategory
	Users      []models.User
	Tickets    []models.Ticket
	Ratings    []models.Rating
	Aggregates []models.DailyAggregatedRating
}

// CreateBasicTestData creates a standard set of test data
func CreateBasicTestData() *TestData {
	return &TestData{
		Categories: []models.RatingCategory{
			{ID: 1, Name: "Quality", Weight: 0.6},
			{ID: 2, Name: "Speed", Weight: 0.4},
			{ID: 3, Name: "Communication", Weight: 0.5},
			{ID: 4, Name: "Deleted Category", Weight: 0.1, DeletedAt: &time.Time{}},
		},
		Users: []models.User{
			{ID: 1, Name: "John Doe"},
			{ID: 2, Name: "Jane Smith"},
		},
		Tickets: []models.Ticket{
			{ID: 1, Subject: "Test Ticket 1", CreatedAt: time.Now().AddDate(0, 0, -10)},
			{ID: 2, Subject: "Test Ticket 2", CreatedAt: time.Now().AddDate(0, 0, -5)},
			{ID: 3, Subject: "Test Ticket 3", CreatedAt: time.Now().AddDate(0, 0, -3)},
		},
	}
}

// CreateRatingsForPeriod creates ratings within a specific time period
func CreateRatingsForPeriod(baseTime time.Time, daysBack int) []models.Rating {
	return []models.Rating{
		{Rating: 5.0, CreatedAt: baseTime.AddDate(0, 0, -daysBack), TicketID: 1, RatingCategoryID: 1, ReviewerID: 1, RevieweeID: 2},
		{Rating: 4.0, CreatedAt: baseTime.AddDate(0, 0, -daysBack+1), TicketID: 1, RatingCategoryID: 2, ReviewerID: 1, RevieweeID: 2},
		{Rating: 3.5, CreatedAt: baseTime.AddDate(0, 0, -daysBack+2), TicketID: 2, RatingCategoryID: 1, ReviewerID: 2, RevieweeID: 1},
		{Rating: 4.5, CreatedAt: baseTime.AddDate(0, 0, -daysBack+3), TicketID: 3, RatingCategoryID: 3, ReviewerID: 1, RevieweeID: 2},
	}
}

// CreateAggregatesForPeriod creates aggregated ratings for a specific time period
func CreateAggregatesForPeriod(baseTime time.Time, daysBack int, idOffset int64) []models.DailyAggregatedRating {
	return []models.DailyAggregatedRating{
		{ID: idOffset + 1, Time: baseTime.AddDate(0, 0, -daysBack), RatingCategoryID: 1, RatingsCount: 10, Value: 0.85, CalculatedAt: baseTime},
		{ID: idOffset + 2, Time: baseTime.AddDate(0, 0, -daysBack+1), RatingCategoryID: 2, RatingsCount: 8, Value: 0.76, CalculatedAt: baseTime},
		{ID: idOffset + 3, Time: baseTime.AddDate(0, 0, -daysBack+2), RatingCategoryID: 1, RatingsCount: 12, Value: 0.92, CalculatedAt: baseTime},
	}
}

// SeedBasicData seeds the database with basic test data
func SeedBasicData(t *testing.T, db *gorm.DB) *TestData {
	data := CreateBasicTestData()
	
	// Seed categories
	for _, category := range data.Categories {
		if err := db.Create(&category).Error; err != nil {
			t.Fatalf("Failed to seed rating category: %v", err)
		}
	}

	// Seed users
	for _, user := range data.Users {
		if err := db.Create(&user).Error; err != nil {
			t.Fatalf("Failed to seed user: %v", err)
		}
	}

	// Seed tickets
	for _, ticket := range data.Tickets {
		if err := db.Create(&ticket).Error; err != nil {
			t.Fatalf("Failed to seed ticket: %v", err)
		}
	}

	return data
}

// SeedRatingsAndAggregates seeds ratings and aggregates for testing
func SeedRatingsAndAggregates(t *testing.T, db *gorm.DB) {
	now := time.Now()
	
	// Create ratings for different periods
	currentPeriodRatings := CreateRatingsForPeriod(now, 5)
	oldRatings := []models.Rating{
		{Rating: 2.0, CreatedAt: now.AddDate(0, 0, -15), TicketID: 1, RatingCategoryID: 1, ReviewerID: 1, RevieweeID: 2},
	}
	
	allRatings := append(currentPeriodRatings, oldRatings...)
	for _, rating := range allRatings {
		if err := db.Create(&rating).Error; err != nil {
			t.Fatalf("Failed to seed rating: %v", err)
		}
	}

	// Create aggregates for current and previous periods
	currentAggregates := CreateAggregatesForPeriod(now, 5, 0)
	previousAggregates := CreateAggregatesForPeriod(now, 12, 10) // Different ID offset
	
	// Update previous aggregates with different values for comparison tests
	for i := range previousAggregates {
		previousAggregates[i].Value = 0.70 + float64(i)*0.05 // 0.70, 0.75, 0.80
		previousAggregates[i].CalculatedAt = now.AddDate(0, 0, -7)
	}
	
	allAggregates := append(currentAggregates, previousAggregates...)
	for _, aggregate := range allAggregates {
		if err := db.Create(&aggregate).Error; err != nil {
			t.Fatalf("Failed to seed aggregated rating: %v", err)
		}
	}
}

// SeedCompleteTestData seeds both basic data and ratings/aggregates
func SeedCompleteTestData(t *testing.T, db *gorm.DB) *TestData {
	data := SeedBasicData(t, db)
	SeedRatingsAndAggregates(t, db)
	return data
}