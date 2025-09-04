package models

import "gorm.io/gorm"

type TicketingCategory struct {
	gorm.Model
	TouristSpotID uint   `gorm:"not null"`
	CategoryName  string `gorm:"not null"`
	ContextID     uint
	Description   string
}