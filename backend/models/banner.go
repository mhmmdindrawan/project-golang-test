package models

import "gorm.io/gorm"

type Banner struct {
	gorm.Model
	ImageURL string `gorm:"not null"`
	Link     string
}