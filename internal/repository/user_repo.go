package repository

import (
	"errors"
	"fmt"
	"hris-tools/internal/models"
	"hris-tools/internal/utils"

	"gorm.io/gorm"
)

type UserRepository interface {
	Create(user *models.User, balance *models.LeaveBalance) error
	UserByID(id uint) (*models.User, error)
	UserByName(name string) (*models.User, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db}
}

// create new user
func (r *userRepository) Create(user *models.User, balance *models.LeaveBalance) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return utils.ErrUserAlreadyExists
			}
			return fmt.Errorf("create user: %w", err)
		}

		balance.UserID = user.ID

		if err := tx.Create(balance).Error; err != nil {
			return fmt.Errorf("create leave balance: %w", err)
		}
		return nil
	})
}

// find user by ID
func (r *userRepository) UserByID(id uint) (*models.User, error) {
	var user models.User

	if err := r.db.First(&user, id).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// find user by name
func (r *userRepository) UserByName(name string) (*models.User, error) {
	var user models.User

	if err := r.db.Preload("Role").First(&user, "name = ?", name).Error; err != nil {
		return nil, err
	}

	return &user, nil
}
