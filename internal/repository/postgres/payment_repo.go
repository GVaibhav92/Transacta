package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/GVaibhav92/Transacta/internal/domain"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

type PaymentRepo struct {
	db *DB
}

func NewPaymentRepo(db *DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

type scanner interface {
	Scan(dest ...any) error
}

const paymentColumns = `
	id, merchant_id, amount, currency, status, description,
	idempotency_key, failure_reason, metadata, created_at, updated_at`

func scanPayment(s scanner) (*domain.Payment, error) {
	p := &domain.Payment{}
	var status string
	var description, idempotencyKey, failureReason sql.NullString
	var metadataRaw []byte

	err := s.Scan(
		&p.ID,
		&p.MerchantID,
		&p.Amount,
		&p.Currency,
		&status,
		&description,
		&idempotencyKey,
		&failureReason,
		&metadataRaw,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	p.Status = domain.PaymentStatus(status)
	p.Description = description.String
	p.IdempotencyKey = idempotencyKey.String
	p.FailureReason = failureReason.String

	if len(metadataRaw) > 0 {
		if err := json.Unmarshal(metadataRaw, &p.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshal payment metadata: %w", err)
		}
	}

	return p, nil
}

// inserts a new payment record.
func (r *PaymentRepo) Create(ctx context.Context, payment *domain.Payment) error {
	metadataJSON, err := json.Marshal(payment.Metadata)
	if err != nil {
		return fmt.Errorf("marshal payment metadata: %w", err)
	}

	idempotencyKey := sql.NullString{String: payment.IdempotencyKey, Valid: payment.IdempotencyKey != ""}

	query := `
		INSERT INTO payments (id, merchant_id, amount, currency, status, description, idempotency_key, failure_reason, metadata, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING created_at, updated_at`

	now := time.Now().UTC()
	payment.CreatedAt = now
	payment.UpdatedAt = now

	err = r.db.QueryRowContext(ctx, query,
		payment.ID,
		payment.MerchantID,
		payment.Amount,
		payment.Currency,
		string(payment.Status),
		payment.Description,
		idempotencyKey,
		payment.FailureReason,
		metadataJSON,
		payment.CreatedAt,
		payment.UpdatedAt,
	).Scan(&payment.CreatedAt, &payment.UpdatedAt)

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return domain.ErrDuplicateIdempotencyKey
		}
		return fmt.Errorf("create payment: %w", err)
	}

	return nil
}

// retrieves a single payment by its primary key.
func (r *PaymentRepo) FindByID(ctx context.Context, id uuid.UUID) (*domain.Payment, error) {
	query := fmt.Sprintf(`SELECT %s FROM payments WHERE id = $1`, paymentColumns)

	payment, err := scanPayment(r.db.QueryRowContext(ctx, query, id))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, fmt.Errorf("find payment by id: %w", err)
	}
	return payment, nil
}

// retrieves a page of payments belonging to one merchant,newest first.
func (r *PaymentRepo) FindByMerchantID(ctx context.Context, merchantID uuid.UUID, limit, offset int) ([]*domain.Payment, error) {
	query := fmt.Sprintf(
		`SELECT %s FROM payments WHERE merchant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		paymentColumns,
	)

	rows, err := r.db.QueryContext(ctx, query, merchantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("find payments by merchant id: %w", err)
	}
	defer rows.Close()

	payments := make([]*domain.Payment, 0)
	for rows.Next() {
		payment, err := scanPayment(rows)
		if err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		payments = append(payments, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payments: %w", err)
	}

	return payments, nil
}

// retrieves a payment by the idempotency key  merchant supplied at creation time.
func (r *PaymentRepo) FindByIdempotencyKey(ctx context.Context, merchantID uuid.UUID, key string) (*domain.Payment, error) {
	query := fmt.Sprintf(
		`SELECT %s FROM payments WHERE merchant_id = $1 AND idempotency_key = $2`,
		paymentColumns,
	)

	payment, err := scanPayment(r.db.QueryRowContext(ctx, query, merchantID, key))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, fmt.Errorf("find payment by idempotency key: %w", err)
	}
	return payment, nil
}

// transitions a payment's status
func (r *PaymentRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.PaymentStatus, failureReason string) error {
	query := `
		UPDATE payments
		SET status = $1, failure_reason = $2, updated_at = NOW()
		WHERE id = $3`

	result, err := r.db.ExecContext(ctx, query, string(status), failureReason, id)
	if err != nil {
		return fmt.Errorf("update payment status: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("update payment status: %w", err)
	}
	if affected == 0 {
		return domain.ErrPaymentNotFound
	}

	return nil
}

// retrieves a page of payments across all merchants, newest first.
func (r *PaymentRepo) List(ctx context.Context, limit, offset int) ([]*domain.Payment, error) {
	query := fmt.Sprintf(
		`SELECT %s FROM payments ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		paymentColumns,
	)

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	payments := make([]*domain.Payment, 0)
	for rows.Next() {
		payment, err := scanPayment(rows)
		if err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		payments = append(payments, payment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate payments: %w", err)
	}

	return payments, nil
}
