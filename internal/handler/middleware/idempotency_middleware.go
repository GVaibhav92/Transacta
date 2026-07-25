package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/GVaibhav92/Transacta/internal/dto"
	"github.com/GVaibhav92/Transacta/internal/repository"
	"github.com/GVaibhav92/Transacta/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	HeaderIdempotencyKey = "Idempotency-Key"
	ContextKeyPaymentID  = "payment_id"
)

// records the ID of a payment just created by the handler
func SetPaymentID(c *gin.Context, id uuid.UUID) {
	c.Set(ContextKeyPaymentID, id)
}

// retrieves the payment ID set by SetPaymentID, if any.
func GetPaymentID(c *gin.Context) (uuid.UUID, bool) {
	raw, exists := c.Get(ContextKeyPaymentID)
	if !exists {
		return uuid.UUID{}, false
	}
	id, ok := raw.(uuid.UUID)
	return id, ok
}

// enforces exactly-once processing for mutating requests
func Idempotency(repo repository.IdempotencyRepository, paymentService *service.PaymentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		idempotencyKey := c.GetHeader(HeaderIdempotencyKey)
		if idempotencyKey == "" {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Idempotency-Key header is required"})
			return
		}

		merchantID, ok := GetUserID(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "missing authentication context"})
			return
		}

		bodyBytes, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "unable to read request body"})
			return
		}

		c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))

		requestHash, err := hashRequestBody(bodyBytes)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
			return
		}

		ctx := c.Request.Context()

		result, err := repo.TryBegin(ctx, merchantID, idempotencyKey, requestHash)
		if err != nil {
			c.Error(err)
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"error": "idempotency service unavailable, please retry"})
			return
		}

		switch result.State {
		case repository.InProgress:
			c.AbortWithStatusJSON(http.StatusConflict, gin.H{"error": "a request with this idempotency key is already in progress"})
			return

		case repository.Completed:
			if result.RequestHash != requestHash {
				c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{"error": "idempotency key reused with a different request payload"})
				return
			}
			payment, err := paymentService.GetPayment(ctx, result.PaymentID, merchantID)
			if err != nil {
				c.Error(err)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "an internal error occurred"})
				return
			}
			c.AbortWithStatusJSON(http.StatusOK, dto.NewPaymentResponse(payment))
			return

		case repository.Acquired:
			c.Next()

			if c.Writer.Status() == http.StatusCreated {
				paymentID, ok := GetPaymentID(c)
				if !ok {
					_ = repo.Release(ctx, merchantID, idempotencyKey)
					return
				}
				if err := repo.Complete(ctx, merchantID, idempotencyKey, paymentID, requestHash); err != nil {
					c.Error(err)
				}
				return
			}
		default:
			c.Error(fmt.Errorf("unknown idempotency state"))
			c.AbortWithStatusJSON(
				http.StatusInternalServerError,
				gin.H{"error": "internal server error"},
			)
			_ = repo.Release(ctx, merchantID, idempotencyKey)
		}
	}
}

func hashRequestBody(body []byte) (string, error) {
	var req dto.CreatePaymentRequest
	if err := json.Unmarshal(body, &req); err != nil {
		return "", err
	}

	canonical, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}
