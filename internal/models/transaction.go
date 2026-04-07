package models

import (
	"time"

	"gorm.io/gorm"
)

type Transaction struct {
	gorm.Model
	Name       string    `json:"name" gorm:"not null"`
	Amount     int64     `json:"amount" gorm:"not null"`
	IsIncome   bool      `json:"is_income" gorm:"default:false"`
	Date       time.Time `json:"date" gorm:"not null"`
	UserID     uint      `json:"user_id" gorm:"not null"`
	CategoryID uint      `json:"category_id" gorm:"not null"`
	Category   Category  `json:"category" gorm:"foreignKey:CategoryID"`
}
