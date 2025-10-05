package models

import "time"

type Ticket struct {
	ID        int       `json:"id" gorm:"primaryKey;autoIncrement"`
	Subject   string    `json:"subject" gorm:"not null"`
	CreatedAt time.Time `json:"created_at" gorm:"not null type:datetime"`
}
