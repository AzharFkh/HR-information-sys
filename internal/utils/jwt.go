package utils

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ErrMissingJWTKey = errors.New("JWT_KEY environment variable is not set")

// GetJWTKey reads and validates JWT_KEY at runtime so it respects env files loaded in main.
func GetJWTKey() ([]byte, error) {
	key := os.Getenv("JWT_KEY")
	if strings.TrimSpace(key) == "" {
		return nil, ErrMissingJWTKey
	}
	return []byte(key), nil
}

type JWTClaim struct {
	UserID uint   `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type TokenPayload struct {
	UserID uint
	Role   string
}

// digunakan saat login
func GenerateToken(payload TokenPayload) (string, error) {
	key, err := GetJWTKey()
	if err != nil {
		return "", err
	}

	expirationTime := time.Now().Add(time.Hour) // 1 jam

	claims := &JWTClaim{
		UserID: payload.UserID,
		Role:   payload.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(key)
}

// digunakan di midlleware
func ValidateToken(tokenString string) (*JWTClaim, error) {
	key, err := GetJWTKey()
	if err != nil {
		return nil, err
	}

	token, err := jwt.ParseWithClaims(tokenString, &JWTClaim{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("invalid token algorithm")
		}
		return key, nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaim)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
