package domain

import (
	"time"

	"github.com/google/uuid"
)

type RefundStatus string

const (
	RefundStatusPending    RefundStatus = "pending"
	RefundStatusProcessing RefundStatus = "processing"
	RefundStatusSucceeded  RefundStatus = "succeeded"
	RefundStatusFailed     RefundStatus = "failed"
)

type Refund struct {
	ID            uuid.UUID
	PaymentID     uuid.UUID
	MerchantID    uuid.UUID
	Amount        int64
	Reason        string
	Status        RefundStatus
	FailureReason string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type CreateRefundInput struct {
	PaymentID  uuid.UUID
	MerchantID uuid.UUID
	Amount     int64
	Reason     string
}
