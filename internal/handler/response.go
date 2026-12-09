package handler

import (
	"context"
	"errors"
	"hris-tools/internal/utils"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func respondError(c *gin.Context, err error) {
	if errors.Is(err, context.DeadlineExceeded) {
		c.JSON(http.StatusGatewayTimeout, gin.H{
			"error":   http.StatusText(http.StatusGatewayTimeout),
			"message": "system took too long to response",
		})
		return
	}

	var appErr *utils.AppError
	if errors.As(err, &appErr) {
		if appErr.Code >= http.StatusInternalServerError && appErr.Err != nil {
			log.Printf("internal error: %v", appErr.Err)
		}
		c.JSON(appErr.Code, gin.H{
			"error":   http.StatusText(appErr.Code),
			"message": appErr.Message,
		})
		return
	}

	log.Printf("unexpected error: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{
		"error":   http.StatusText(http.StatusInternalServerError),
		"message": "internal server error",
	})
}
