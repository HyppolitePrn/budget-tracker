package models

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	Name   string `json:"name" gorm:"not null"`
	Color  string `json:"color" gorm:"default:'#6366f1'"`
	UserID uint   `json:"user_id" gorm:"not null"`
}
