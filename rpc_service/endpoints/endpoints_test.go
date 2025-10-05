package endpoints

import (
	"context"
	"testing"
	"ticket-scoring-service/domain/models"
	"ticket-scoring-service/testutil"
	"time"
)

func TestOverallQualityScore(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)

	now := time.Now()
	start := now.AddDate(0, 0, -6)
	end := now.AddDate(0, 0, -1)

	ctx := context.Background()
	score, err := OverallQualityScore(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Expected: (0.85 + 0.76 + 0.92) / 3 = 2.53 / 3 = 0.8433...
	expected := (0.85 + 0.76 + 0.92) / 3
	if !testutil.AlmostEqual(score, expected) {
		t.Errorf("Expected score %f, got %f", expected, score)
	}
}

func TestOverallQualityScore_NoData(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)

	// Query for a period with no data
	now := time.Now()
	start := now.AddDate(0, 0, -30)
	end := now.AddDate(0, 0, -20)

	ctx := context.Background()
	score, err := OverallQualityScore(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if score != 0.0 {
		t.Errorf("Expected score 0.0 for empty period, got %f", score)
	}
}

func TestOverallQualityScore_EmptyDB(t *testing.T) {
	db := testutil.SetupTestDB(t)

	now := time.Now()
	start := now.AddDate(0, 0, -6)
	end := now.AddDate(0, 0, -1)

	ctx := context.Background()
	score, err := OverallQualityScore(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if score != 0.0 {
		t.Errorf("Expected score 0.0 for empty database, got %f", score)
	}
}

func TestPeriodOverPeriodScoreChange(t *testing.T) {
	db := testutil.SetupTestDB(t)
	
	// Create rating categories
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
	
	// Create aggregated ratings for current period (last 5 days)
	currentPeriodAggregates := []models.DailyAggregatedRating{
		{ID: 1, Time: now.AddDate(0, 0, -5), RatingCategoryID: 1, RatingsCount: 10, Value: 0.85, CalculatedAt: now},
		{ID: 2, Time: now.AddDate(0, 0, -4), RatingCategoryID: 2, RatingsCount: 8, Value: 0.76, CalculatedAt: now},
		{ID: 3, Time: now.AddDate(0, 0, -3), RatingCategoryID: 1, RatingsCount: 12, Value: 0.92, CalculatedAt: now},
	}

	// Create aggregated ratings for previous period (6-10 days ago, same length as current period)
	previousPeriodAggregates := []models.DailyAggregatedRating{
		{ID: 4, Time: now.AddDate(0, 0, -10), RatingCategoryID: 1, RatingsCount: 15, Value: 0.70, CalculatedAt: now.AddDate(0, 0, -7)},
		{ID: 5, Time: now.AddDate(0, 0, -9), RatingCategoryID: 2, RatingsCount: 6, Value: 0.65, CalculatedAt: now.AddDate(0, 0, -7)},
		{ID: 6, Time: now.AddDate(0, 0, -8), RatingCategoryID: 1, RatingsCount: 8, Value: 0.80, CalculatedAt: now.AddDate(0, 0, -7)},
	}

	allAggregates := append(currentPeriodAggregates, previousPeriodAggregates...)
	for _, aggregate := range allAggregates {
		if err := db.Create(&aggregate).Error; err != nil {
			t.Fatalf("Failed to seed aggregated rating: %v", err)
		}
	}

	// Test with current period: 6 days ago to 1 day ago (5 day period)
	start := now.AddDate(0, 0, -6)
	end := now.AddDate(0, 0, -1)

	ctx := context.Background()
	change, err := PeriodOverPeriodScoreChange(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Current period (days -6 to -1): (0.85 + 0.76 + 0.92) / 3 = 0.8433...
	// Previous period (days -11 to -6): (0.70 + 0.65 + 0.80) / 3 = 0.7166...
	// Change: 0.8433... - 0.7166... = 0.1266...
	currentScore := (0.85 + 0.76 + 0.92) / 3
	previousScore := (0.70 + 0.65 + 0.80) / 3
	expected := currentScore - previousScore

	if !testutil.AlmostEqual(change, expected) {
		t.Errorf("Expected change %f, got %f", expected, change)
	}
}

func TestPeriodOverPeriodScoreChange_NoPreviousData(t *testing.T) {
	db := testutil.SetupTestDB(t)
	
	// Only create current period data
	now := time.Now()
	aggregates := []models.DailyAggregatedRating{
		{ID: 1, Time: now.AddDate(0, 0, -5), RatingCategoryID: 1, RatingsCount: 10, Value: 0.85, CalculatedAt: now},
	}

	for _, aggregate := range aggregates {
		if err := db.Create(&aggregate).Error; err != nil {
			t.Fatalf("Failed to seed aggregated rating: %v", err)
		}
	}

	start := now.AddDate(0, 0, -6)
	end := now.AddDate(0, 0, -1)

	ctx := context.Background()
	change, err := PeriodOverPeriodScoreChange(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Current period has data (0.85), previous period has no data (0.0)
	// Change should be 0.85 - 0.0 = 0.85
	expected := 0.85
	if !testutil.AlmostEqual(change, expected) {
		t.Errorf("Expected change %f, got %f", expected, change)
	}
}

func TestScoresByTicket(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)

	now := time.Now()
	start := now.AddDate(0, 0, -6)
	end := now.AddDate(0, 0, -1)

	ctx := context.Background()
	scores, err := ScoresByTicket(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	// Verify we have scores for the expected tickets
	if len(scores) == 0 {
		t.Fatal("Expected scores for tickets, got empty map")
	}

	// Check ticket 1 scores
	ticket1Scores, exists := scores[1]
	if !exists {
		t.Fatal("Expected scores for ticket 1")
	}

	// Ticket 1 has:
	// - Quality: 5.0 * 0.6 = 3.0, max: 0.6 * 5 = 3.0, score: 3.0/3.0 = 1.0
	// - Speed: 4.0 * 0.4 = 1.6, max: 0.4 * 5 = 2.0, score: 1.6/2.0 = 0.8
	if qualityScore, exists := ticket1Scores["Quality"]; !exists {
		t.Error("Expected Quality score for ticket 1")
	} else if !testutil.AlmostEqual(qualityScore, 1.0) {
		t.Errorf("Expected Quality score 1.0 for ticket 1, got %f", qualityScore)
	}

	if speedScore, exists := ticket1Scores["Speed"]; !exists {
		t.Error("Expected Speed score for ticket 1")
	} else if !testutil.AlmostEqual(speedScore, 0.8) {
		t.Errorf("Expected Speed score 0.8 for ticket 1, got %f", speedScore)
	}

	// Check ticket 2 scores
	ticket2Scores, exists := scores[2]
	if !exists {
		t.Fatal("Expected scores for ticket 2")
	}

	// Ticket 2 has:
	// - Quality: 3.5 * 0.6 = 2.1, max: 0.6 * 5 = 3.0, score: 2.1/3.0 = 0.7
	if qualityScore, exists := ticket2Scores["Quality"]; !exists {
		t.Error("Expected Quality score for ticket 2")
	} else if !testutil.AlmostEqual(qualityScore, 0.7) {
		t.Errorf("Expected Quality score 0.7 for ticket 2, got %f", qualityScore)
	}

	// Check ticket 3 scores
	ticket3Scores, exists := scores[3]
	if !exists {
		t.Fatal("Expected scores for ticket 3")
	}

	// Ticket 3 has:
	// - Communication: 4.5 * 0.5 = 2.25, max: 0.5 * 5 = 2.5, score: 2.25/2.5 = 0.9
	if commScore, exists := ticket3Scores["Communication"]; !exists {
		t.Error("Expected Communication score for ticket 3")
	} else if !testutil.AlmostEqual(commScore, 0.9) {
		t.Errorf("Expected Communication score 0.9 for ticket 3, got %f", commScore)
	}
}

func TestScoresByTicket_NoData(t *testing.T) {
	db := testutil.SetupTestDB(t)
	testutil.SeedCompleteTestData(t, db)

	// Query for a period with no data
	now := time.Now()
	start := now.AddDate(0, 0, -30)
	end := now.AddDate(0, 0, -20)

	ctx := context.Background()
	scores, err := ScoresByTicket(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(scores) != 0 {
		t.Errorf("Expected empty scores for empty period, got %d entries", len(scores))
	}
}

func TestScoresByTicket_NoCategories(t *testing.T) {
	db := testutil.SetupTestDB(t)

	// Only create ratings without categories
	now := time.Now()
	ratings := []models.Rating{
		{Rating: 5.0, CreatedAt: now.AddDate(0, 0, -5), TicketID: 1, RatingCategoryID: 1, ReviewerID: 1, RevieweeID: 2},
	}

	for _, rating := range ratings {
		if err := db.Create(&rating).Error; err != nil {
			t.Fatalf("Failed to seed rating: %v", err)
		}
	}

	start := now.AddDate(0, 0, -6)
	end := now.AddDate(0, 0, -1)

	ctx := context.Background()
	scores, err := ScoresByTicket(ctx, db, start, end)

	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if len(scores) != 0 {
		t.Errorf("Expected empty scores when no categories exist, got %d entries", len(scores))
	}
}