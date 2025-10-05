/*
CREATE TABLE "rating_categories" ( id integer PRIMARY KEY AUTOINCREMENT, name text NOT NULL, weight integer NOT NULL )

CREATE TABLE "tickets" (id integer PRIMARY KEY AUTOINCREMENT,subject text NOT NULL,`created_at` datetime NOT NULL)

CREATE TABLE users ( id integer PRIMARY KEY AUTOINCREMENT, name text NOT NULL )

CREATE TABLE ratings ( id integer PRIMARY KEY AUTOINCREMENT, rating integer NOT NULL, ticket_id integer NOT NULL, rating_category_id integer NOT NULL, reviewer_id integer NOT NULL, reviewee_id integer NOT NULL, created_at datetime, FOREIGN KEY (ticket_id) REFERENCES tickets (id), FOREIGN KEY (reviewer_id) REFERENCES users (id), FOREIGN KEY (reviewee_id) REFERENCES users (id), FOREIGN KEY (rating_category_id) REFERENCES rating_catregories (id) )
*/

package db

import (
	"log"
	"ticket-scoring-service/domain/models"

	"gorm.io/gorm"
)

func createTableIfNotExists(db *gorm.DB, model interface{}) {
	if !db.Migrator().HasTable(model) {
		if err := db.Migrator().CreateTable(model); err != nil {
			log.Fatalf("failed to create table %T: %v", model, err)
		}
	}
}

func RunMigrations(db *gorm.DB) {
	tx := db.Begin()

	// createTableIfNotExists(tx, &models.RatingCategory{})
	tx.AutoMigrate(&models.RatingCategory{})

	createTableIfNotExists(tx, &models.Ticket{})
	createTableIfNotExists(tx, &models.User{})
	createTableIfNotExists(tx, &models.Rating{})
	createTableIfNotExists(tx, &models.DailyAggregatedRating{})

	if err := tx.Commit().Error; err != nil {
		log.Fatal("failed to commit transaction:", err)
	}

	log.Println("Database migration completed successfully")
}
