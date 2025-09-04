package models

import "gorm.io/gorm"

type Ticket struct {
	gorm.Model
	TouristSpotID      uint   `gorm:"not null"`
	TicketingCategoryID uint   `gorm:"not null"`
	TicketCode         string `gorm:"not null"`
	TransactionID      uint
	OriginDate         string
}