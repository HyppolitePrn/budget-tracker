package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Email        string        `json:"email" gorm:"uniqueIndex; not null"`
	Password     string        `json:"-"`
	Transactions []Transaction `json:"transactions, omitempty"`
	Categories   []Category    `json:"category, omitempty"`
}
