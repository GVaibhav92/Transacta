package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/GVaibhav92/Transacta/internal/repository"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// record is the internal wire format stored in Redis for an idempotency key
type record struct {
	Status      string `json:"status"`
	PaymentID   string `json:"payment_id,omitempty"`
	RequestHash string `json:"request_hash"`
}

const (
	statusInProgress = "in_progress"
	statusCompleted  = "completed"
)

type IdempotencyRepository struct {
	client       *redis.Client
	lockTTL      time.Duration
	completedTTL time.Duration
}

// compile-time check
var _ repository.IdempotencyRepository = (*IdempotencyRepository)(nil)

func NewIdempotencyRepository(client *redis.Client, lockTTL, completedTTL time.Duration) *IdempotencyRepository {
	return &IdempotencyRepository{
		client:       client,
		lockTTL:      lockTTL,
		completedTTL: completedTTL,
	}
}

func buildKey(merchantID uuid.UUID, key string) string {
	return fmt.Sprintf("idempotency:%s:%s", merchantID, key)
}

func (r *IdempotencyRepository) TryBegin(ctx context.Context, merchantID uuid.UUID, key string, requestHash string) (repository.BeginResult, error) {
	redisKey := buildKey(merchantID, key)

	payload, err := json.Marshal(record{Status: statusInProgress, RequestHash: requestHash})
	if err != nil {
		return repository.BeginResult{}, fmt.Errorf("marshal idempotency record: %w", err)
	}

	// SET key value NX EX ttl — atomic acquire-if-absent.
	acquired, err := r.client.SetNX(ctx, redisKey, payload, r.lockTTL).Result()
	if err != nil {
		return repository.BeginResult{}, fmt.Errorf("acquire idempotency lock: %w", err)
	}
	if acquired {
		return repository.BeginResult{State: repository.Acquired, RequestHash: requestHash}, nil
	}

	// Someone already holds (or held) this key — inspect it.
	existing, err := r.client.Get(ctx, redisKey).Bytes()
	if errors.Is(err, redis.Nil) {
		// Rare race: the record expired between our failed SetNX and this
		// GET. It's available now — retry acquisition once.
		return r.TryBegin(ctx, merchantID, key, requestHash)
	}
	if err != nil {
		return repository.BeginResult{}, fmt.Errorf("read idempotency record: %w", err)
	}

	var rec record
	if err := json.Unmarshal(existing, &rec); err != nil {
		return repository.BeginResult{}, fmt.Errorf("unmarshal idempotency record: %w", err)
	}

	if rec.Status == statusCompleted {
		paymentID, err := uuid.Parse(rec.PaymentID)
		if err != nil {
			return repository.BeginResult{}, fmt.Errorf("parse stored payment id: %w", err)
		}
		return repository.BeginResult{
			State:       repository.Completed,
			PaymentID:   paymentID,
			RequestHash: rec.RequestHash,
		}, nil
	}

	return repository.BeginResult{State: repository.InProgress, RequestHash: rec.RequestHash}, nil
}

func (r *IdempotencyRepository) Complete(ctx context.Context, merchantID uuid.UUID, key string, paymentID uuid.UUID, requestHash string) error {
	redisKey := buildKey(merchantID, key)

	payload, err := json.Marshal(record{
		Status:      statusCompleted,
		PaymentID:   paymentID.String(),
		RequestHash: requestHash,
	})
	if err != nil {
		return fmt.Errorf("marshal idempotency record: %w", err)
	}

	if err := r.client.Set(ctx, redisKey, payload, r.completedTTL).Err(); err != nil {
		return fmt.Errorf("complete idempotency record: %w", err)
	}
	return nil
}

func (r *IdempotencyRepository) Release(ctx context.Context, merchantID uuid.UUID, key string) error {
	redisKey := buildKey(merchantID, key)
	if err := r.client.Del(ctx, redisKey).Err(); err != nil {
		return fmt.Errorf("release idempotency lock: %w", err)
	}
	return nil
}
