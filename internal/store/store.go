package store

import "github.com/HyppolitePrn/budget-tracker/internal/models"

type Store interface {
	// Users
	CreateUser(user *models.User) error
	GetUserByEmail(email string) (*models.User, error)

	// Categories
	CreateCategory(category *models.Category) error
	GetCategoriesByUser(userID uint) ([]models.Category, error)
	DeleteCategory(id, userID uint) error

	// Transactions
	CreateTransaction(tx *models.Transaction) error
	GetTransactionsByUser(userID uint) ([]models.Transaction, error)
	GetTransactionByID(id, userID uint) (*models.Transaction, error)
	UpdateTransaction(tx *models.Transaction) error
	DeleteTransaction(id, userID uint) error
}
