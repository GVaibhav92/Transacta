package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/GVaibhav92/Transacta/internal/config"
	"github.com/GVaibhav92/Transacta/internal/handler"
	"github.com/GVaibhav92/Transacta/internal/repository/postgres"
	redisrepo "github.com/GVaibhav92/Transacta/internal/repository/redis"
	"github.com/GVaibhav92/Transacta/internal/router"
	"github.com/GVaibhav92/Transacta/internal/service"
	goredis "github.com/redis/go-redis/v9"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[FATAL] configuration error: %v", err)
	}

	log.Printf("[INFO] starting %s (env=%s)", cfg.App.Name, cfg.App.Env)

	db, err := postgres.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("[FATAL] database connection failed: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			log.Printf("[WARN] error closing database: %v", err)
		}
	}()

	log.Printf("[INFO] database connected (host=%s db=%s)", cfg.Database.Host, cfg.Database.Name)

	redisClient := goredis.NewClient(&goredis.Options{
		Addr:     cfg.Redis.Addr(),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("[WARN] error closing redis client: %v", err)
		}
	}()

	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPing()
	if err := redisClient.Ping(pingCtx).Err(); err != nil {
		log.Fatalf("[FATAL] redis connection failed: %v", err)
	}
	log.Printf("[INFO] redis connected (addr=%s)", cfg.Redis.Addr())

	// Repositories
	userRepo := postgres.NewUserRepo(db)
	paymentRepo := postgres.NewPaymentRepo(db)
	idempotencyRepo := redisrepo.NewIdempotencyRepository(
		redisClient,
		cfg.Redis.IdempotencyLockTTL,
		cfg.Redis.IdempotencyCompletedTTL,
	)

	// Services
	authService := service.NewAuthService(userRepo, cfg.JWT)
	paymentService := service.NewPaymentService(paymentRepo)

	// Handlers
	authHandler := handler.NewAuthHandler(authService)
	paymentHandler := handler.NewPaymentHandler(paymentService)

	// Router
	ginRouter := router.New(
		cfg.JWT.Secret,
		router.Handlers{
			Auth:    authHandler,
			Payment: paymentHandler,
		},
		idempotencyRepo,
		paymentService,
	)

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      ginRouter,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	serverErr := make(chan error, 1)

	go func() {
		log.Printf("[INFO] api server listening on :%d", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- fmt.Errorf("server listen error: %w", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		log.Fatalf("[FATAL] %v", err)

	case sig := <-quit:
		log.Printf("[INFO] received signal %s — initiating graceful shutdown", sig)

		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("[ERROR] graceful shutdown incomplete: %v", err)
			os.Exit(1)
		}

		log.Printf("[INFO] %s stopped cleanly", cfg.App.Name)
	}
}
