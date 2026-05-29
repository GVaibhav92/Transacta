package domain

import (
	"time"

	"github.com/google/uuid"
)

type WebhookEventType string

const (
	EventPaymentSucceeded WebhookEventType = "payment.succeeded"
	EventPaymentFailed    WebhookEventType = "payment.failed"
	EventRefundProcessed  WebhookEventType = "refund.processed"
)

var AllWebhookEvents = []WebhookEventType{
	EventPaymentSucceeded,
	EventPaymentFailed,
	EventRefundProcessed,
}

func IsValidEvent(e WebhookEventType) bool {
	for _, valid := range AllWebhookEvents {
		if e == valid {
			return true
		}
	}
	return false
}

type Webhook struct {
	ID         uuid.UUID
	MerchantID uuid.UUID
	URL        string
	SecretHash string
	Events     []WebhookEventType
	IsActive   bool
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (w *Webhook) SubscribesTo(event WebhookEventType) bool {
	if !w.IsActive {
		return false
	}
	for _, e := range w.Events {
		if e == event {
			return true
		}
	}
	return false
}

type WebhookPayload struct {
	EventID   uuid.UUID        `json:"event_id"`
	EventType WebhookEventType `json:"event_type"`
	CreatedAt time.Time        `json:"created_at"`
	Data      any              `json:"data"`
}
