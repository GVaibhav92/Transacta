package handler

import (
	"net/http"
	"strconv"

	"github.com/GVaibhav92/Transacta/internal/domain"
	"github.com/GVaibhav92/Transacta/internal/dto"
	"github.com/GVaibhav92/Transacta/internal/handler/middleware"
	"github.com/GVaibhav92/Transacta/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	defaultPageLimit = 20
	maxPageLimit     = 100
)

type PaymentHandler struct {
	paymentService *service.PaymentService
}

func NewPaymentHandler(paymentService *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{paymentService: paymentService}
}

type listPaymentsResponse struct {
	Payments []dto.PaymentResponse `json:"payments"`
	Limit    int                   `json:"limit"`
	Offset   int                   `json:"offset"`
	Count    int                   `json:"count"`
}

// handles POST /api/v1/payments.
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	merchantID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "missing authentication context"})
		return
	}

	var req dto.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	idempotencyKey := c.GetHeader(middleware.HeaderIdempotencyKey)

	payment, err := h.paymentService.CreatePayment(c.Request.Context(), domain.CreatePaymentInput{
		MerchantID:     merchantID,
		Amount:         req.Amount,
		Currency:       req.Currency,
		Description:    req.Description,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		handleError(c, err)
		return
	}

	middleware.SetPaymentID(c, payment.ID)

	c.JSON(http.StatusCreated, dto.NewPaymentResponse(payment))
}

// handles GET /api/v1/payments/:id.
func (h *PaymentHandler) GetPayment(c *gin.Context) {
	merchantID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "missing authentication context"})
		return
	}

	paymentID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payment id"})
		return
	}

	payment, err := h.paymentService.GetPayment(c.Request.Context(), paymentID, merchantID)
	if err != nil {
		handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.NewPaymentResponse(payment))
}

// handles GET /api/v1/payments.
func (h *PaymentHandler) ListPayments(c *gin.Context) {
	merchantID, ok := middleware.GetUserID(c)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "missing authentication context"})
		return
	}

	limit := parseQueryInt(c, "limit", defaultPageLimit)
	if limit <= 0 || limit > maxPageLimit {
		limit = defaultPageLimit
	}

	offset := parseQueryInt(c, "offset", 0)
	if offset < 0 {
		offset = 0
	}

	payments, err := h.paymentService.ListPayments(c.Request.Context(), merchantID, limit, offset)
	if err != nil {
		handleError(c, err)
		return
	}

	responses := make([]dto.PaymentResponse, 0, len(payments))
	for _, p := range payments {
		responses = append(responses, dto.NewPaymentResponse(p))
	}

	c.JSON(http.StatusOK, listPaymentsResponse{
		Payments: responses,
		Limit:    limit,
		Offset:   offset,
		Count:    len(responses),
	})
}

func parseQueryInt(c *gin.Context, key string, fallback int) int {
	raw := c.Query(key)
	if raw == "" {
		return fallback
	}
	val, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return val
}
