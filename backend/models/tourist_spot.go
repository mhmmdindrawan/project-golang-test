package models

import "gorm.io/gorm"

type TouristSpot struct {
	gorm.Model
	PartnerID  uint   `gorm:"not null"`
	TourName   string `gorm:"not null"`
	Address    string
	Description string
}