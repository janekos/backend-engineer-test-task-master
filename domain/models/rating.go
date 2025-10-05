package models

import (
	"time"
)

type Rating struct {
	ID               int            `json:"id" gorm:"primaryKey;autoIncrement"`
	Rating           int            `json:"rating" gorm:"not null"`
	CreatedAt        time.Time      `json:"created_at" gorm:"not null type:datetime"`
	TicketID         int            `json:"ticket_id"`
	Ticket           Ticket         `gorm:"foreignKey:TicketID"`
	RatingCategoryID int            `json:"rating_category_id"`
	RatingCategory   RatingCategory `gorm:"foreignKey:RatingCategoryID"`
	ReviewerID       int            `json:"reviewer_id"`
	Reviewer         User           `gorm:"foreignKey:ReviewerID"`
	RevieweeID       int            `json:"reviewee_id"`
	Reviewee         User           `gorm:"foreignKey:RevieweeID"`
}
