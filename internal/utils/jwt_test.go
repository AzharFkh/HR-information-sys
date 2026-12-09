package utils_test

import (
	"hris-tools/internal/utils"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestJWT_RequiresConfiguredKey(t *testing.T) {
	t.Setenv("JWT_KEY", "")

	key, err := utils.GetJWTKey()
	assert.Nil(t, key)
	assert.ErrorIs(t, err, utils.ErrMissingJWTKey)

	token, err := utils.GenerateToken(utils.TokenPayload{UserID: 1, Role: "employee"})
	assert.Empty(t, token)
	assert.ErrorIs(t, err, utils.ErrMissingJWTKey)

	claims, err := utils.ValidateToken("any.token.here")
	assert.Nil(t, claims)
	assert.ErrorIs(t, err, utils.ErrMissingJWTKey)
}

func TestJWT_GenerateAndValidate(t *testing.T) {
	t.Setenv("JWT_KEY", "super-secret-test-key")

	token, err := utils.GenerateToken(utils.TokenPayload{
		UserID: 42,
		Role:   "hr",
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	claims, err := utils.ValidateToken(token)
	assert.NoError(t, err)
	assert.Equal(t, uint(42), claims.UserID)
	assert.Equal(t, "hr", claims.Role)
}
