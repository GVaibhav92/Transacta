package dto

import (
	"time"

	"github.com/GVaibhav92/Transacta/internal/domain"
	"github.com/google/uuid"
)

type CreatePaymentRequest struct {
	Amount      int64  `json:"amount" binding:"required"`
	Currency    string `json:"currency" binding:"required,len=3"`
	Description string `json:"description"`
}

type PaymentResponse struct {
	ID            uuid.UUID            `json:"id"`
	MerchantID    uuid.UUID            `json:"merchant_id"`
	Amount        int64                `json:"amount"`
	Currency      string               `json:"currency"`
	Status        domain.PaymentStatus `json:"status"`
	Description   string               `json:"description,omitempty"`
	FailureReason string               `json:"failure_reason,omitempty"`
	Metadata      map[string]any       `json:"metadata,omitempty"`
	CreatedAt     time.Time            `json:"created_at"`
	UpdatedAt     time.Time            `json:"updated_at"`
}

// maps a domain payment to its HTTP representation.
func NewPaymentResponse(p *domain.Payment) PaymentResponse {
	return PaymentResponse{
		ID:            p.ID,
		MerchantID:    p.MerchantID,
		Amount:        p.Amount,
		Currency:      p.Currency,
		Status:        p.Status,
		Description:   p.Description,
		FailureReason: p.FailureReason,
		Metadata:      p.Metadata,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}
}
