package models

import "gorm.io/gorm"

type Payment struct {
	gorm.Model
	OrderID     uint   `gorm:"not null"`
	CustomerID  uint   `gorm:"not null"`
	OrderStatus string `gorm:"not null"`
	TotalPrice  float64 `gorm:"not null"`
}