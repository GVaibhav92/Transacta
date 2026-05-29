package domain

import (
	"time"

	"github.com/google/uuid"
)

type PaymentStatus string

const (
	PaymentStatusPending    PaymentStatus = "pending"
	PaymentStatusProcessing PaymentStatus = "processing"
	PaymentStatusSucceeded  PaymentStatus = "succeeded"
	PaymentStatusFailed     PaymentStatus = "failed"
	PaymentStatusRefunding  PaymentStatus = "refunding"
	PaymentStatusRefunded   PaymentStatus = "refunded"
)

var validTransitions = map[PaymentStatus][]PaymentStatus{
	PaymentStatusPending: {
		PaymentStatusProcessing,
	},
	PaymentStatusProcessing: {
		PaymentStatusSucceeded,
		PaymentStatusFailed,
	},
	PaymentStatusSucceeded: {
		PaymentStatusRefunding,
	},
	PaymentStatusRefunding: {
		PaymentStatusRefunded,
		// Refunding can fail and return to succeeded for retry
		PaymentStatusSucceeded,
	},
	PaymentStatusFailed:   {},
	PaymentStatusRefunded: {},
}

type Payment struct {
	ID             uuid.UUID
	MerchantID     uuid.UUID
	Amount         int64
	Currency       string
	Status         PaymentStatus
	Description    string
	IdempotencyKey string
	FailureReason  string
	Metadata       map[string]any
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// reports whether transitioning from the current status
// to the target status is permitted by the state machine.
func (p *Payment) CanTransitionTo(target PaymentStatus) bool {
	allowed, exists := validTransitions[p.Status]
	if !exists {
		return false
	}
	for _, s := range allowed {
		if s == target {
			return true
		}
	}
	return false
}

// attempts to move the payment to the target status.
func (p *Payment) TransitionTo(target PaymentStatus) error {
	if !p.CanTransitionTo(target) {
		return ErrInvalidStateTransition
	}
	p.Status = target
	p.UpdatedAt = time.Now().UTC()
	return nil
}

func (p *Payment) IsTerminal() bool {
	transitions := validTransitions[p.Status]
	return len(transitions) == 0
}

func (p *Payment) CanBeRefunded() bool {
	return p.Status == PaymentStatusSucceeded
}

type CreatePaymentInput struct {
	MerchantID     uuid.UUID
	Amount         int64
	Currency       string
	Description    string
	IdempotencyKey string
	Metadata       map[string]any
}
