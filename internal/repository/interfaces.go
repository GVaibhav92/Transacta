package repository

import (
	"context"

	"github.com/GVaibhav92/Transacta/internal/domain"
	"github.com/google/uuid"
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
}

type PaymentRepository interface {
	Create(ctx context.Context, payment *domain.Payment) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error)
	FindByMerchantID(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]*domain.Payment, error)
	FindByIdempotencyKey(ctx context.Context, merchantID uuid.UUID, key string) (*domain.Payment, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.PaymentStatus, failureReason string) error
	List(ctx context.Context, limit, offset int) ([]*domain.Payment, error)
}

type IdempotencyState int

const (
	Acquired IdempotencyState = iota
	InProgress
	Completed
)

type BeginResult struct {
	State       IdempotencyState
	PaymentID   uuid.UUID
	RequestHash string
}

type IdempotencyRepository interface {
	TryBegin(ctx context.Context, merchantID uuid.UUID, key string, requestHash string) (BeginResult, error)
	Complete(ctx context.Context, merchantID uuid.UUID, key string, paymentID uuid.UUID, requestHash string) error
	Release(ctx context.Context, merchantID uuid.UUID, key string) error
}

type RefundRepository interface {
	Create(ctx context.Context, refund *domain.Refund) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Refund, error)
	FindByPaymentID(ctx context.Context, paymentID uuid.UUID) ([]*domain.Refund, error)
	TotalRefundedAmount(ctx context.Context, paymentID uuid.UUID) (int64, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.RefundStatus, failureReason string) error
}

type LedgerRepository interface {
	CreateEntries(ctx context.Context, entries []domain.LedgerEntry) error
	FindByReference(ctx context.Context, referenceID uuid.UUID, referenceType domain.ReferenceType) ([]*domain.LedgerEntry, error)
}

type WebhookRepository interface {
	Create(ctx context.Context, webhook *domain.Webhook) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Webhook, error)
	FindByMerchantID(ctx context.Context, merchantID uuid.UUID) ([]*domain.Webhook, error)
	FindActiveByEvent(ctx context.Context, event domain.WebhookEventType) ([]*domain.Webhook, error)
	Update(ctx context.Context, webhook *domain.Webhook) error
	Delete(ctx context.Context, id uuid.UUID) error
}
