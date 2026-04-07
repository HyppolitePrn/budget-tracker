package store

import (
	"github.com/HyppolitePrn/budget-tracker/internal/models"
	"gorm.io/gorm"
)

type GormStore struct {
	db *gorm.DB
}

func NewGormStore(db *gorm.DB) *GormStore {
	return &GormStore{db: db}
}

// Users

func (s *GormStore) CreateUser(user *models.User) error {
	return s.db.Create(user).Error
}

func (s *GormStore) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := s.db.Where("email = ?", email).First(&user).Error
	return &user, err
}

// Categories

func (s *GormStore) CreateCategory(category *models.Category) error {
	return s.db.Create(category).Error
}

func (s *GormStore) GetCategoriesByUser(userID uint) ([]models.Category, error) {
	var categories []models.Category
	err := s.db.Where("user_id = ?", userID).Find(&categories).Error
	return categories, err
}

func (s *GormStore) DeleteCategory(id, userID uint) error {
	result := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Category{})
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}

// Transactions

func (s *GormStore) CreateTransaction(tx *models.Transaction) error {
	return s.db.Create(tx).Error
}

func (s *GormStore) GetTransactionsByUser(userID uint) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := s.db.Where("user_id = ?", userID).Preload("Category").Find(&transactions).Error
	return transactions, err
}

func (s *GormStore) GetTransactionByID(id, userID uint) (*models.Transaction, error) {
	var tx models.Transaction
	err := s.db.Where("id = ? AND user_id = ?", id, userID).Preload("Category").First(&tx).Error
	return &tx, err
}

func (s *GormStore) UpdateTransaction(tx *models.Transaction) error {
	return s.db.Save(tx).Error
}

func (s *GormStore) DeleteTransaction(id, userID uint) error {
	result := s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Transaction{})
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return result.Error
}
