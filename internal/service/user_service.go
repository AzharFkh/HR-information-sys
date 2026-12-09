package service

import (
	"errors"
	"fmt"
	"hris-tools/internal/dto"
	"hris-tools/internal/models"
	"hris-tools/internal/repository"
	"hris-tools/internal/utils"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var ErrInvalidCredentials = errors.New("invalid username or password")

type UserService interface {
	CreateUser(req dto.UserRegister) (*models.User, error)
	Login(req dto.UserLogin) (string, error)
}

type userService struct {
	repo     repository.UserRepository
	roleRepo repository.RoleRepository
}

func NewUserService(
	repo repository.UserRepository,
	roleRepo repository.RoleRepository,
) UserService {
	return &userService{
		repo:     repo,
		roleRepo: roleRepo,
	}
}

func (s *userService) CreateUser(req dto.UserRegister) (*models.User, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 3 || len(name) > 100 {
		return nil, utils.NewClientError("name must be between 3 and 100 characters")
	}
	if strings.TrimSpace(req.Password) == "" || len(req.Password) < 6 {
		return nil, utils.NewClientError("password must be at least 6 characters")
	}
	if len([]byte(req.Password)) > 72 {
		return nil, utils.NewClientError("password must not exceed 72 bytes")
	}

	// password hashing
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// insert default role
	role, err := s.roleRepo.FindByName("employee") // default as employee

	if err != nil {
		return nil, err
	}

	user := models.User{
		Name:     name,
		Password: string(hashed),
		RoleID:   role.ID,
	}

	leaveBalance := models.LeaveBalance{Quota: 12} // standard 12

	// insert to db
	if err := s.repo.Create(&user, &leaveBalance); err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) || errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, repository.ErrUserAlreadyExists
		}
		return nil, err
	}

	return &user, nil
}

func (s *userService) Login(req dto.UserLogin) (string, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || req.Password == "" || len([]byte(req.Password)) > 72 {
		return "", ErrInvalidCredentials
	}

	user, err := s.repo.UserByName(name)

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("failed to fetch user: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))

	if err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := utils.GenerateToken(utils.TokenPayload{
		UserID: user.ID,
		Role:   user.Role.Name,
	})

	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}
	return token, nil
}
