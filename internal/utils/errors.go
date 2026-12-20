package utils

import (
	"errors"
	"fmt"
	"net/http"
)

// Sentinel errors terpusat untuk pengecekan dengan errors.Is.
var (
	ErrNotFound           = errors.New("resource not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid username or password")
	ErrLeaveNotPending    = errors.New("pengajuan cuti tidak lagi berstatus PENDING")
	ErrInsufficientQuota  = errors.New("kuota cuti karyawan tidak mencukupi")
	ErrInvalidRedeemCode  = errors.New("invalid redeem code")
)

// AppError membungkus HTTP status code, pesan aman untuk client, dan underlying error.
type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func Wrap(code int, msg string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: msg,
		Err:     err,
	}
}

func BadRequest(msg string, err ...error) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Message: msg,
		Err:     firstErr(err),
	}
}

func Unauthorized(msg string, err ...error) *AppError {
	return &AppError{
		Code:    http.StatusUnauthorized,
		Message: msg,
		Err:     firstErr(err),
	}
}

func Forbidden(msg string, err ...error) *AppError {
	return &AppError{
		Code:    http.StatusForbidden,
		Message: msg,
		Err:     firstErr(err),
	}
}

func NotFound(msg string, err ...error) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Message: msg,
		Err:     firstErr(err),
	}
}

func Conflict(msg string, err ...error) *AppError {
	return &AppError{
		Code:    http.StatusConflict,
		Message: msg,
		Err:     firstErr(err),
	}
}

func GatewayTimeout(msg string, err ...error) *AppError {
	return &AppError{
		Code:    http.StatusGatewayTimeout,
		Message: msg,
		Err:     firstErr(err),
	}
}

func Internal(msg string, err error) *AppError {
	return &AppError{
		Code:    http.StatusInternalServerError,
		Message: msg,
		Err:     err,
	}
}

func firstErr(errs []error) error {
	if len(errs) > 0 {
		return errs[0]
	}
	return nil
}
