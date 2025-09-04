package models

import "gorm.io/gorm"

type OrderItem struct {
	gorm.Model
	OrderID   uint   `gorm:"not null"`
	TicketID  uint   `gorm:"not null"`
	Quantity  int    `gorm:"not null"`
	UnitPrice float64 `gorm:"not null"`
}