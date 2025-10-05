package models

import "time"

type RatingCategory struct {
	ID        int64      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name      string     `json:"name"`
	Weight    float64    `json:"weight"`
	DeletedAt *time.Time `json:"deleted_at" gorm:"type:datetime"`
}

func (RatingCategory) TableName() string {
	return "rating_categories"
}
