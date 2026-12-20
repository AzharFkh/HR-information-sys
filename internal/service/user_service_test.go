package service_test

import (
	"errors"
	"hris-tools/internal/dto"
	"hris-tools/internal/mocks"
	"hris-tools/internal/models"
	"hris-tools/internal/service"
	"hris-tools/internal/utils"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func TestCreateUser_Success(t *testing.T) {
	t.Setenv("REGISTER_REDEEM_CODE", "HRIS2026")

	userRepo := new(mocks.MockUserRepository)
	roleRepo := new(mocks.MockRoleRepository)
	userService := service.NewUserService(userRepo, roleRepo)

	req := dto.UserRegister{
		Name:       "Vicky",
		Password:   "password1234",
		RedeemCode: "HRIS2026",
	}

	mockRole := &models.Role{
		ID:   3,
		Name: "employee",
	}

	roleRepo.On("FindByName", "employee").Return(mockRole, nil)

	userRepo.On("Create", mock.AnythingOfType("*models.User"), mock.AnythingOfType("*models.LeaveBalance")).Return(nil)

	result, err := userService.CreateUser(req)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "Vicky", result.Name)
	assert.Equal(t, mockRole.ID, result.RoleID)

	assert.NotEqual(t, "password1234", result.Password)

	roleRepo.AssertExpectations(t)
	userRepo.AssertExpectations(t)
}

func TestCreateUser_ValidationAndErrors(t *testing.T) {
	t.Run("Error - Nama kosong atau terlalu pendek", func(t *testing.T) {
		t.Setenv("REGISTER_REDEEM_CODE", "HRIS2026")
		userRepo := new(mocks.MockUserRepository)
		roleRepo := new(mocks.MockRoleRepository)
		userService := service.NewUserService(userRepo, roleRepo)

		result, err := userService.CreateUser(dto.UserRegister{
			Name:       "   ",
			Password:   "password1234",
			RedeemCode: "HRIS2026",
		})

		var appErr *utils.AppError
		assert.Nil(t, result)
		assert.ErrorAs(t, err, &appErr)
		roleRepo.AssertNotCalled(t, "FindByName", mock.Anything)
		userRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})

	t.Run("Error - Password terlalu pendek", func(t *testing.T) {
		t.Setenv("REGISTER_REDEEM_CODE", "HRIS2026")
		userRepo := new(mocks.MockUserRepository)
		roleRepo := new(mocks.MockRoleRepository)
		userService := service.NewUserService(userRepo, roleRepo)

		result, err := userService.CreateUser(dto.UserRegister{
			Name:       "Vicky",
			Password:   "123",
			RedeemCode: "HRIS2026",
		})

		var appErr *utils.AppError
		assert.Nil(t, result)
		assert.ErrorAs(t, err, &appErr)
		roleRepo.AssertNotCalled(t, "FindByName", mock.Anything)
	})

	t.Run("Error - Password melebihi 72 byte", func(t *testing.T) {
		t.Setenv("REGISTER_REDEEM_CODE", "HRIS2026")
		userRepo := new(mocks.MockUserRepository)
		roleRepo := new(mocks.MockRoleRepository)
		userService := service.NewUserService(userRepo, roleRepo)

		result, err := userService.CreateUser(dto.UserRegister{
			Name:       "Vicky",
			Password:   strings.Repeat("a", 73),
			RedeemCode: "HRIS2026",
		})

		var appErr *utils.AppError
		assert.Nil(t, result)
		assert.ErrorAs(t, err, &appErr)
		roleRepo.AssertNotCalled(t, "FindByName", mock.Anything)
	})

	t.Run("Error - Redeem code bukan alfanumerik", func(t *testing.T) {
		t.Setenv("REGISTER_REDEEM_CODE", "HRIS2026")
		userRepo := new(mocks.MockUserRepository)
		roleRepo := new(mocks.MockRoleRepository)
		userService := service.NewUserService(userRepo, roleRepo)

		result, err := userService.CreateUser(dto.UserRegister{
			Name:       "Vicky",
			Password:   "password1234",
			RedeemCode: "HRIS-2026!",
		})

		var appErr *utils.AppError
		assert.Nil(t, result)
		assert.ErrorAs(t, err, &appErr)
		assert.Equal(t, 400, appErr.Code)
		roleRepo.AssertNotCalled(t, "FindByName", mock.Anything)
	})

	t.Run("Error - REGISTER_REDEEM_CODE kosong di env (fail-closed)", func(t *testing.T) {
		t.Setenv("REGISTER_REDEEM_CODE", "")
		userRepo := new(mocks.MockUserRepository)
		roleRepo := new(mocks.MockRoleRepository)
		userService := service.NewUserService(userRepo, roleRepo)

		result, err := userService.CreateUser(dto.UserRegister{
			Name:       "Vicky",
			Password:   "password1234",
			RedeemCode: "HRIS2026",
		})

		var appErr *utils.AppError
		assert.Nil(t, result)
		assert.ErrorAs(t, err, &appErr)
		assert.Equal(t, 500, appErr.Code)
		roleRepo.AssertNotCalled(t, "FindByName", mock.Anything)
	})

	t.Run("Error - Redeem code salah atau beda kapitalisasi (case-sensitive)", func(t *testing.T) {
		t.Setenv("REGISTER_REDEEM_CODE", "HRIS2026")
		userRepo := new(mocks.MockUserRepository)
		roleRepo := new(mocks.MockRoleRepository)
		userService := service.NewUserService(userRepo, roleRepo)

		result, err := userService.CreateUser(dto.UserRegister{
			Name:       "Vicky",
			Password:   "password1234",
			RedeemCode: "hris2026",
		})

		var appErr *utils.AppError
		assert.Nil(t, result)
		assert.ErrorAs(t, err, &appErr)
		assert.Equal(t, 403, appErr.Code)
		assert.ErrorIs(t, err, utils.ErrInvalidRedeemCode)
		roleRepo.AssertNotCalled(t, "FindByName", mock.Anything)
	})

	t.Run("Error - User sudah terdaftar", func(t *testing.T) {
		t.Setenv("REGISTER_REDEEM_CODE", "HRIS2026")
		userRepo := new(mocks.MockUserRepository)
		roleRepo := new(mocks.MockRoleRepository)
		userService := service.NewUserService(userRepo, roleRepo)

		roleRepo.On("FindByName", "employee").Return(&models.Role{ID: 3, Name: "employee"}, nil)
		userRepo.On("Create", mock.AnythingOfType("*models.User"), mock.AnythingOfType("*models.LeaveBalance")).Return(utils.ErrUserAlreadyExists)

		result, err := userService.CreateUser(dto.UserRegister{
			Name:       "Vicky",
			Password:   "password1234",
			RedeemCode: "HRIS2026",
		})

		assert.Nil(t, result)
		assert.ErrorIs(t, err, utils.ErrUserAlreadyExists)
		roleRepo.AssertExpectations(t)
		userRepo.AssertExpectations(t)
	})

	t.Run("Error - DB error saat FindByName bukan duplicate", func(t *testing.T) {
		t.Setenv("REGISTER_REDEEM_CODE", "HRIS2026")
		userRepo := new(mocks.MockUserRepository)
		roleRepo := new(mocks.MockRoleRepository)
		userService := service.NewUserService(userRepo, roleRepo)

		dbErr := errors.New("connection refused")
		roleRepo.On("FindByName", "employee").Return(nil, dbErr)

		result, err := userService.CreateUser(dto.UserRegister{
			Name:       "Vicky",
			Password:   "password1234",
			RedeemCode: "HRIS2026",
		})

		assert.Nil(t, result)
		assert.ErrorIs(t, err, dbErr)
		userRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
	})
}

func TestLogin_Success(t *testing.T) {
	t.Setenv("JWT_KEY", "test-secret-key")

	userRepo := new(mocks.MockUserRepository)
	roleRepo := new(mocks.MockRoleRepository)
	userService := service.NewUserService(userRepo, roleRepo)

	const username = "bambang"
	const plainPassword = "password4321"

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)

	mockUser := &models.User{
		Model: gorm.Model{
			ID: 1,
		},
		Name:     username,
		Password: string(hashedPassword),
		RoleID:   3,

		Role: models.Role{
			ID:   3,
			Name: "employee",
		},
	}

	req := dto.UserLogin{
		Name:     username,
		Password: plainPassword,
	}

	userRepo.On("UserByName", username).Return(mockUser, nil)

	token, err := userService.Login(req)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	userRepo.AssertExpectations(t)
}

func TestLogin_WrongPass(t *testing.T) {

	userRepo := new(mocks.MockUserRepository)
	roleRepo := new(mocks.MockRoleRepository)

	userService := service.NewUserService(userRepo, roleRepo)

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password1234"), bcrypt.DefaultCost)

	mockUser := &models.User{
		Model: gorm.Model{
			ID: 1,
		},
		Name:     "Bambang",
		Password: string(hashedPassword),
		RoleID:   3,

		Role: models.Role{
			ID:   3,
			Name: "employee",
		},
	}

	req := dto.UserLogin{Name: "bambang", Password: "salah-pass"}

	userRepo.On("UserByName", "bambang").Return(mockUser, nil)

	token, err := userService.Login(req)

	assert.ErrorIs(t, err, utils.ErrInvalidCredentials)
	assert.Empty(t, token)
	userRepo.AssertExpectations(t)

}

func TestLogin_UserNotFound(t *testing.T) {
	userRepo := new(mocks.MockUserRepository)
	roleRepo := new(mocks.MockRoleRepository)
	userService := service.NewUserService(userRepo, roleRepo)

	req := dto.UserLogin{Name: "tidak-ada", Password: "apa-saja"}

	userRepo.On("UserByName", "tidak-ada").Return(nil, gorm.ErrRecordNotFound)

	token, err := userService.Login(req)

	assert.ErrorIs(t, err, utils.ErrInvalidCredentials)
	assert.Empty(t, token)
	userRepo.AssertExpectations(t)
}
