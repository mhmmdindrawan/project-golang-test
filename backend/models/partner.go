package models

import "gorm.io/gorm"

type Partner struct {
	gorm.Model
	UserID      uint   `gorm:"not null"`
	PartnerName string `gorm:"not null"`
	Context     string
}