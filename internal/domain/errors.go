package domain

import "errors"

// Resource not found errors
var (
	ErrUserNotFound    = errors.New("user not found")
	ErrPaymentNotFound = errors.New("payment not found")
	ErrRefundNotFound  = errors.New("refund not found")
	ErrWebhookNotFound = errors.New("webhook not found")
)

// Conflict/duplicate errors
var (
	ErrEmailAlreadyExists      = errors.New("email already exists")
	ErrDuplicateIdempotencyKey = errors.New("duplicate idempotency key")
)

// Authorization errors
var (
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden: insufficient permissions")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountDisabled    = errors.New("account is disabled")
	ErrInvalidRole        = errors.New("role is invalid")
)

// Payment state machine errors
var (
	ErrInvalidStateTransition = errors.New("invalid payment state transition")
	ErrPaymentNotSucceeded    = errors.New("payment has not succeeded — cannot refund")
	ErrPaymentAlreadyRefunded = errors.New("payment has already been fully refunded")
	ErrRefundExceedsPayment   = errors.New("refund amount exceeds original payment amount")
)

// Validation errors
var (
	ErrInvalidAmount   = errors.New("amount must be greater than zero")
	ErrInvalidCurrency = errors.New("invalid currency code")
	ErrInvalidToken    = errors.New("invalid or expired token")
)
