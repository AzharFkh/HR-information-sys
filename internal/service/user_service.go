package service

import (
	"crypto/subtle"
	"errors"
	"fmt"
	"hris-tools/internal/dto"
	"hris-tools/internal/models"
	"hris-tools/internal/repository"
	"hris-tools/internal/utils"
	"os"
	"strings"
	"unicode"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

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

func validateRedeemCode(input string) error {
	code := strings.TrimSpace(input)
	if code == "" {
		return utils.BadRequest("redeem code is required")
	}
	for _, r := range code {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return utils.BadRequest("redeem code must contain only letters and numbers")
		}
	}

	expected := strings.TrimSpace(os.Getenv("REGISTER_REDEEM_CODE"))
	if expected == "" {
		return utils.Internal("registration is not configured", errors.New("REGISTER_REDEEM_CODE is not set"))
	}

	if subtle.ConstantTimeCompare([]byte(code), []byte(expected)) != 1 {
		return utils.Forbidden("invalid redeem code", utils.ErrInvalidRedeemCode)
	}
	return nil
}

func (s *userService) CreateUser(req dto.UserRegister) (*models.User, error) {
	if err := validateRedeemCode(req.RedeemCode); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(req.Name)
	if len(name) < 3 || len(name) > 100 {
		return nil, utils.BadRequest("name must be between 3 and 100 characters")
	}
	if strings.TrimSpace(req.Password) == "" || len(req.Password) < 6 {
		return nil, utils.BadRequest("password must be at least 6 characters")
	}
	if len([]byte(req.Password)) > 72 {
		return nil, utils.BadRequest("password must not exceed 72 bytes")
	}

	// password hashing
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, utils.Internal("failed to process password", err)
	}

	// insert default role
	role, err := s.roleRepo.FindByName("employee") // default as employee
	if err != nil {
		return nil, utils.Internal("failed to fetch role", err)
	}

	user := models.User{
		Name:     name,
		Password: string(hashed),
		RoleID:   role.ID,
	}

	leaveBalance := models.LeaveBalance{Quota: 12} // standard 12

	// insert to db
	if err := s.repo.Create(&user, &leaveBalance); err != nil {
		if errors.Is(err, utils.ErrUserAlreadyExists) || errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, utils.Conflict("user already exists", utils.ErrUserAlreadyExists)
		}
		return nil, utils.Internal("failed to create user", err)
	}

	return &user, nil
}

func (s *userService) Login(req dto.UserLogin) (string, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || req.Password == "" || len([]byte(req.Password)) > 72 {
		return "", utils.Unauthorized("invalid username or password", utils.ErrInvalidCredentials)
	}

	user, err := s.repo.UserByName(name)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", utils.Unauthorized("invalid username or password", utils.ErrInvalidCredentials)
		}
		return "", utils.Internal("failed to fetch user", fmt.Errorf("failed to fetch user: %w", err))
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return "", utils.Unauthorized("invalid username or password", utils.ErrInvalidCredentials)
	}

	token, err := utils.GenerateToken(utils.TokenPayload{
		UserID: user.ID,
		Role:   user.Role.Name,
	})
	if err != nil {
		return "", utils.Internal("failed to generate token", fmt.Errorf("failed to generate token: %w", err))
	}
	return token, nil
}
