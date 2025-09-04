package models

import "gorm.io/gorm"

type AccessLog struct {
	gorm.Model
	UserID    uint   `gorm:"not null"`
	Action    string `gorm:"not null"`
	LoginTime string
	LogoutTime string
}