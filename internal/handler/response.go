package handler

import (
	"errors"
	"net/http"

	"github.com/GVaibhav92/Transacta/internal/domain"
	"github.com/gin-gonic/gin"
)

func successResponse(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

func errorResponse(c *gin.Context, status int, message string) {
	c.JSON(status, gin.H{"error": message})
}

func handleError(c *gin.Context, err error) {
	switch {
	// 404 Not Found
	case errors.Is(err, domain.ErrUserNotFound),
		errors.Is(err, domain.ErrPaymentNotFound),
		errors.Is(err, domain.ErrRefundNotFound),
		errors.Is(err, domain.ErrWebhookNotFound):
		errorResponse(c, http.StatusNotFound, err.Error())

	// 409 Conflict
	case errors.Is(err, domain.ErrEmailAlreadyExists),
		errors.Is(err, domain.ErrDuplicateIdempotencyKey):
		errorResponse(c, http.StatusConflict, err.Error())

	// 401 Unauthorized
	case errors.Is(err, domain.ErrUnauthorized),
		errors.Is(err, domain.ErrInvalidCredentials),
		errors.Is(err, domain.ErrInvalidToken):
		errorResponse(c, http.StatusUnauthorized, err.Error())

	// 403 Forbidden
	case errors.Is(err, domain.ErrForbidden),
		errors.Is(err, domain.ErrAccountDisabled):
		errorResponse(c, http.StatusForbidden, err.Error())

	// 422 Unprocessable Entity — business rule violations
	case errors.Is(err, domain.ErrInvalidStateTransition),
		errors.Is(err, domain.ErrPaymentNotSucceeded),
		errors.Is(err, domain.ErrPaymentAlreadyRefunded),
		errors.Is(err, domain.ErrRefundExceedsPayment),
		errors.Is(err, domain.ErrInvalidAmount),
		errors.Is(err, domain.ErrInvalidCurrency):
		errorResponse(c, http.StatusUnprocessableEntity, err.Error())

	// 500 Internal Server Error — anything else
	default:
		c.Error(err) // attaches error to Gin context for logging middleware
		errorResponse(c, http.StatusInternalServerError, "an internal error occurred")
	}
}
