package models

import "gorm.io/gorm"

type Todo struct {
	gorm.Model
	UserID      uint   `gorm:"not null;index"`
	Title       string `gorm:"not null"`
	Description string
	IsDone      bool `gorm:"default:false"`
}
