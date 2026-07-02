package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AppError is a domain error with an HTTP status code.
type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string { return e.Message }

func NewNotFound(msg string) *AppError    { return &AppError{Code: http.StatusNotFound, Message: msg} }
func NewBadRequest(msg string) *AppError  { return &AppError{Code: http.StatusBadRequest, Message: msg} }
func NewConflict(msg string) *AppError    { return &AppError{Code: http.StatusConflict, Message: msg} }
func NewUnauthorized(msg string) *AppError { return &AppError{Code: http.StatusUnauthorized, Message: msg} }
func NewForbidden(msg string) *AppError   { return &AppError{Code: http.StatusForbidden, Message: msg} }
func NewInternal(msg string) *AppError    { return &AppError{Code: http.StatusInternalServerError, Message: msg} }

// ErrorHandler translates errors set via c.Error() into JSON responses.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err
		var appErr *AppError
		if errors.As(err, &appErr) {
			c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
	}
}
