package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/GVaibhav92/Transacta/internal/domain"
	"github.com/GVaibhav92/Transacta/internal/repository"
	"github.com/google/uuid"
)

type PaymentService struct {
	paymentRepo repository.PaymentRepository
}

func NewPaymentService(paymentRepo repository.PaymentRepository) *PaymentService {
	return &PaymentService{paymentRepo: paymentRepo}
}

// validates the input and creates a new payment record.
func (s *PaymentService) CreatePayment(ctx context.Context, input domain.CreatePaymentInput) (*domain.Payment, error) {
	if input.Amount <= 0 {
		return nil, fmt.Errorf("create payment: %w", domain.ErrInvalidAmount)
	}

	currency := strings.ToUpper(strings.TrimSpace(input.Currency))

	if !isValidCurrencyFormat(input.Currency) {
		return nil, fmt.Errorf("create payment: %w", domain.ErrInvalidCurrency)
	}

	payment := &domain.Payment{
		ID:             uuid.New(),
		MerchantID:     input.MerchantID,
		Amount:         input.Amount,
		Currency:       currency,
		Status:         domain.PaymentStatusPending,
		Description:    input.Description,
		IdempotencyKey: input.IdempotencyKey,
		Metadata:       input.Metadata,
	}

	if err := s.paymentRepo.Create(ctx, payment); err != nil {
		return nil, fmt.Errorf("create payment: %w", err)
	}

	return payment, nil
}

// retrieves a single payment, scoped to the requesting merchant.
func (s *PaymentService) GetPayment(ctx context.Context, paymentID, merchantID uuid.UUID) (*domain.Payment, error) {
	payment, err := s.paymentRepo.FindByID(ctx, paymentID)
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}

	if payment.MerchantID != merchantID {
		return nil, domain.ErrPaymentNotFound
	}

	return payment, nil
}

// retrieves a page of the requesting merchant's payments.
func (s *PaymentService) ListPayments(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]*domain.Payment, error) {
	payments, err := s.paymentRepo.FindByMerchantID(ctx, merchantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	return payments, nil
}

func isValidCurrencyFormat(currency string) bool {
	if len(currency) != 3 {
		return false
	}
	for _, r := range currency {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
