package middleware

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/meowmove/backend/pkg/logger"
	"go.uber.org/zap"
)

// AppError is a domain error with an HTTP status code.
type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string { return e.Message }

func NewNotFound(msg string) *AppError     { return &AppError{Code: http.StatusNotFound, Message: msg} }
func NewBadRequest(msg string) *AppError   { return &AppError{Code: http.StatusBadRequest, Message: msg} }
func NewConflict(msg string) *AppError     { return &AppError{Code: http.StatusConflict, Message: msg} }
func NewUnauthorized(msg string) *AppError { return &AppError{Code: http.StatusUnauthorized, Message: msg} }
func NewForbidden(msg string) *AppError    { return &AppError{Code: http.StatusForbidden, Message: msg} }
func NewInternal(msg string) *AppError     { return &AppError{Code: http.StatusInternalServerError, Message: msg} }

// ErrorHandler translates errors attached via c.Error() into JSON responses and
// routes them to the zap logger so they appear in error.log / warn.log instead
// of leaking into access.log through Gin's built-in logger.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}

		err := c.Errors.Last().Err

		code := http.StatusInternalServerError
		message := "internal server error"
		var appErr *AppError
		if errors.As(err, &appErr) {
			code = appErr.Code
			message = appErr.Message
		}

		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", code),
			zap.String("request_id", c.GetString("requestID")),
			zap.Error(err),
		}
		switch {
		case code >= 500:
			logger.L().Error("http handler error", fields...)
		case code >= 400:
			logger.L().Warn("http handler warning", fields...)
		}

		// Clear errors so Gin's Logger middleware does not duplicate them in access.log.
		c.Errors = c.Errors[:0]

		c.JSON(code, gin.H{"error": message})
	}
}
