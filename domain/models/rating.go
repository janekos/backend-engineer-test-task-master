package models

import (
	"time"
)

type Rating struct {
	ID               int64          `json:"id" gorm:"primaryKey;autoIncrement"`
	Rating           float64        `json:"rating" gorm:"not null"`
	CreatedAt        time.Time      `json:"created_at" gorm:"not null type:datetime"`
	TicketID         int64          `json:"ticket_id"`
	Ticket           Ticket         `gorm:"foreignKey:TicketID"`
	RatingCategoryID int64          `json:"rating_category_id"`
	RatingCategory   RatingCategory `gorm:"foreignKey:RatingCategoryID"`
	ReviewerID       int64          `json:"reviewer_id"`
	Reviewer         User           `gorm:"foreignKey:ReviewerID"`
	RevieweeID       int64          `json:"reviewee_id"`
	Reviewee         User           `gorm:"foreignKey:RevieweeID"`
}
