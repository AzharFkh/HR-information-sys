package handler

import (
	"hris-tools/internal/dto"
	"hris-tools/internal/service"
	"hris-tools/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	UserService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
	return &UserHandler{userService}
}

func (h *UserHandler) Create(c *gin.Context) {
	var req dto.UserRegister

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, utils.BadRequest(err.Error(), err))
		return
	}

	_, err := h.UserService.CreateUser(req)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user created",
	})
}

func (h *UserHandler) Login(c *gin.Context) {
	var req dto.UserLogin

	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, utils.BadRequest(err.Error(), err))
		return
	}

	token, err := h.UserService.Login(req)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "login success",
		"token":   token,
	})
}
