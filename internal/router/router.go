package router

import (
	"fmt"
	"net/http"
	"time"

	"github.com/GVaibhav92/Transacta/internal/domain"
	"github.com/GVaibhav92/Transacta/internal/handler"
	"github.com/GVaibhav92/Transacta/internal/handler/middleware"
	"github.com/GVaibhav92/Transacta/internal/repository"
	"github.com/GVaibhav92/Transacta/internal/service"
	"github.com/gin-gonic/gin"
)

type Handlers struct {
	Auth    *handler.AuthHandler
	Payment *handler.PaymentHandler
	// Phase 8: Refund   *handler.RefundHandler
	// Phase 10: Webhook *handler.WebhookHandler
}

// wires the Gin engine, global middleware, and route groups.
func New(
	jwtSecret string,
	h Handlers,
	idempotencyRepo repository.IdempotencyRepository,
	paymentService *service.PaymentService,
) *gin.Engine {
	engine := gin.New()

	engine.Use(gin.Recovery())
	engine.Use(requestIDMiddleware())
	engine.Use(structuredLogger())

	engine.GET("/health", healthHandler)

	// Public Routes  (/auth/*)
	// No authentication required.
	public := engine.Group("/auth")
	{
		public.POST("/register", h.Auth.Register)
		public.POST("/login", h.Auth.Login)
	}

	// Protected Routes  (/api/v1/*)
	// requires a valid JWT, validated by Authenticate.
	v1 := engine.Group("/api/v1")
	v1.Use(middleware.Authenticate(jwtSecret))
	{
		authRoutes := v1.Group("/auth")
		{
			authRoutes.GET("/me", h.Auth.Me)
		}

		// Payment routes — merchants only
		payments := v1.Group("/payments")
		payments.Use(middleware.RequireRole(domain.RoleMerchant))
		{
			// Idempotency only applies to the mutating (create) route —
			// GET requests are naturally idempotent and don't participate
			// in the lock/retry flow.
			payments.POST("", middleware.Idempotency(idempotencyRepo, paymentService), h.Payment.CreatePayment)
			payments.GET("", h.Payment.ListPayments)
			payments.GET("/:id", h.Payment.GetPayment)
		}

		// Refund routes — wired in Phase 8
		v1.Group("/refunds")

		// Webhook routes — wired in Phase 10
		v1.Group("/webhooks")

		admin := v1.Group("/admin")
		admin.Use(middleware.RequireRole(domain.RoleAdmin))
		_ = admin
	}

	return engine
}

func healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "transacta",
	})
}

func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = fmt.Sprintf("%d", time.Now().UnixNano())
		}
		c.Header("X-Request-ID", requestID)
		c.Set("request_id", requestID)
		c.Next()
	}
}

func structuredLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(p gin.LogFormatterParams) string {
		return fmt.Sprintf("%s\t%s\t%s\t%d\t%s\t%s\n",
			p.TimeStamp.UTC().Format(time.RFC3339),
			p.Method,
			p.Path,
			p.StatusCode,
			p.Latency.Round(time.Millisecond).String(),
			p.ClientIP,
		)
	})
}
