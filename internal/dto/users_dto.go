package dto

import (
	"hris-tools/internal/models"
	"time"
)

type UserRegister struct {
	Name       string `json:"name" binding:"required,min=3,max=100"`
	Password   string `json:"password" binding:"required,min=6,max=72"`
	RedeemCode string `json:"redeem_code" binding:"required"`
}

type UserLogin struct {
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required,max=72"`
}

type UserInformation struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

type UserResponse struct {
	ID        uint      `json:"id" binding:"required"`
	Name      string    `json:"name" binding:"required"`
	CreatedAt time.Time `json:"created_at"`
}

func ToUserResponse(user models.User) UserResponse {

	return UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		CreatedAt: user.CreatedAt,
	}
}
