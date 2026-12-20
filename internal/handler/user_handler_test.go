package handler_test

import (
	"bytes"
	"errors"
	"hris-tools/internal/dto"
	"hris-tools/internal/handler"
	"hris-tools/internal/models"
	"hris-tools/internal/utils"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockUserService struct {
	mock.Mock
}

func (m *mockUserService) CreateUser(req dto.UserRegister) (*models.User, error) {
	args := m.Called(req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *mockUserService) Login(req dto.UserLogin) (string, error) {
	args := m.Called(req)
	return args.String(0), args.Error(1)
}

func TestUserHandler_Create_StatusCodes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("400 ketika payload kosong", func(t *testing.T) {
		svc := new(mockUserService)
		h := handler.NewUserHandler(svc)
		r := gin.New()
		r.POST("/register", h.Create)

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"name":"","password":""}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		svc.AssertNotCalled(t, "CreateUser", mock.Anything)
	})

	t.Run("400 ketika service mengembalikan AppError BadRequest", func(t *testing.T) {
		svc := new(mockUserService)
		h := handler.NewUserHandler(svc)
		r := gin.New()
		r.POST("/register", h.Create)

		svc.On("CreateUser", dto.UserRegister{Name: "   ", Password: "password123", RedeemCode: "HRIS2026"}).
			Return(nil, utils.BadRequest("name must be between 3 and 100 characters"))

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"name":"   ","password":"password123","redeem_code":"HRIS2026"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		svc.AssertExpectations(t)
	})

	t.Run("403 ketika redeem code salah", func(t *testing.T) {
		svc := new(mockUserService)
		h := handler.NewUserHandler(svc)
		r := gin.New()
		r.POST("/register", h.Create)

		svc.On("CreateUser", dto.UserRegister{Name: "vicky", Password: "password123", RedeemCode: "SALAH"}).
			Return(nil, utils.Forbidden("invalid redeem code", utils.ErrInvalidRedeemCode))

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"name":"vicky","password":"password123","redeem_code":"SALAH"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		svc.AssertExpectations(t)
	})

	t.Run("409 ketika user sudah terdaftar", func(t *testing.T) {
		svc := new(mockUserService)
		h := handler.NewUserHandler(svc)
		r := gin.New()
		r.POST("/register", h.Create)

		svc.On("CreateUser", dto.UserRegister{Name: "vicky", Password: "password123", RedeemCode: "HRIS2026"}).
			Return(nil, utils.Conflict("user already exists", utils.ErrUserAlreadyExists))

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"name":"vicky","password":"password123","redeem_code":"HRIS2026"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
		svc.AssertExpectations(t)
	})

	t.Run("500 ketika terjadi internal error bukan duplicate", func(t *testing.T) {
		svc := new(mockUserService)
		h := handler.NewUserHandler(svc)
		r := gin.New()
		r.POST("/register", h.Create)

		svc.On("CreateUser", dto.UserRegister{Name: "vicky", Password: "password123", RedeemCode: "HRIS2026"}).
			Return(nil, errors.New("db connection failed"))

		req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(`{"name":"vicky","password":"password123","redeem_code":"HRIS2026"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		svc.AssertExpectations(t)
	})
}

func TestUserHandler_Login_StatusCodes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("401 ketika kredensial salah", func(t *testing.T) {
		svc := new(mockUserService)
		h := handler.NewUserHandler(svc)
		r := gin.New()
		r.POST("/login", h.Login)

		svc.On("Login", dto.UserLogin{Name: "bambang", Password: "wrong"}).
			Return("", utils.Unauthorized("invalid username or password", utils.ErrInvalidCredentials))

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"name":"bambang","password":"wrong"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
		svc.AssertExpectations(t)
	})

	t.Run("500 ketika terjadi internal error saat login", func(t *testing.T) {
		svc := new(mockUserService)
		h := handler.NewUserHandler(svc)
		r := gin.New()
		r.POST("/login", h.Login)

		svc.On("Login", dto.UserLogin{Name: "bambang", Password: "password123"}).
			Return("", errors.New("jwt key missing"))

		req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(`{"name":"bambang","password":"password123"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		svc.AssertExpectations(t)
	})
}
