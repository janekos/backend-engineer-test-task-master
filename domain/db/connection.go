package db

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func OpenConnection(connectionString string) *gorm.DB {
	if connectionString == "" {
		connectionString = "../database.db?_foreign_keys=on"
	}

	db, dbErr := gorm.Open(
		sqlite.Open(connectionString),
		&gorm.Config{
			DisableForeignKeyConstraintWhenMigrating: false,
		})

	if dbErr != nil {
		log.Fatal("failed to connect database:", dbErr)
	}

	return db
}

func CloseConnection(db *gorm.DB) {
	sqlDB, _ := db.DB()
	sqlDB.Close()
}
