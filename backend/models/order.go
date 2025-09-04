package models

import "gorm.io/gorm"

type Order struct {
	gorm.Model
	CustomerID uint   `gorm:"not null"`
	Status     string `gorm:"not null"`
	TotalPrice float64 `gorm:"not null"`
}