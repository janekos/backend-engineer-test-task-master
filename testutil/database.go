package testutil

import (
	"testing"
	"ticket-scoring-service/domain/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// SetupTestDB creates an in-memory SQLite database for testing
func SetupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Create tables
	err = db.AutoMigrate(
		&models.RatingCategory{},
		&models.Rating{},
		&models.DailyAggregatedRating{},
		&models.User{},
		&models.Ticket{},
	)
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return db
}
