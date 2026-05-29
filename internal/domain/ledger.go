package domain

import (
	"time"

	"github.com/google/uuid"
)

type EntryType string

const (
	EntryTypeDebit  EntryType = "debit"
	EntryTypeCredit EntryType = "credit"
)

type ReferenceType string

const (
	ReferenceTypePayment ReferenceType = "payment"
	ReferenceTypeRefund  ReferenceType = "refund"
)

const PlatformAccountID = "platform"

type LedgerEntry struct {
	ID            uuid.UUID
	ReferenceID   uuid.UUID
	ReferenceType ReferenceType
	AccountID     string
	EntryType     EntryType
	Amount        int64
	Currency      string
	Description   string
	CreatedAt     time.Time
}

func NewPaymentLedgerEntries(payment *Payment) [2]LedgerEntry {
	now := time.Now().UTC()
	desc := "Payment processed"
	if payment.Description != "" {
		desc = payment.Description
	}

	return [2]LedgerEntry{
		{
			ID:            uuid.New(),
			ReferenceID:   payment.ID,
			ReferenceType: ReferenceTypePayment,
			AccountID:     payment.MerchantID.String(),
			EntryType:     EntryTypeDebit,
			Amount:        payment.Amount,
			Currency:      payment.Currency,
			Description:   desc,
			CreatedAt:     now,
		},
		{
			ID:            uuid.New(),
			ReferenceID:   payment.ID,
			ReferenceType: ReferenceTypePayment,
			AccountID:     PlatformAccountID,
			EntryType:     EntryTypeCredit,
			Amount:        payment.Amount,
			Currency:      payment.Currency,
			Description:   desc,
			CreatedAt:     now,
		},
	}
}

func NewRefundLedgerEntries(refund *Refund, currency string) [2]LedgerEntry {
	now := time.Now().UTC()
	desc := "Refund processed"
	if refund.Reason != "" {
		desc = refund.Reason
	}

	return [2]LedgerEntry{
		{
			ID:            uuid.New(),
			ReferenceID:   refund.ID,
			ReferenceType: ReferenceTypeRefund,
			AccountID:     PlatformAccountID,
			EntryType:     EntryTypeDebit,
			Amount:        refund.Amount,
			Currency:      currency,
			Description:   desc,
			CreatedAt:     now,
		},
		{
			ID:            uuid.New(),
			ReferenceID:   refund.ID,
			ReferenceType: ReferenceTypeRefund,
			AccountID:     refund.MerchantID.String(),
			EntryType:     EntryTypeCredit,
			Amount:        refund.Amount,
			Currency:      currency,
			Description:   desc,
			CreatedAt:     now,
		},
	}
}
