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

	"github.com/GVaibhav92/Transacta/internal/config"
	"github.com/GVaibhav92/Transacta/internal/handler"
	"github.com/GVaibhav92/Transacta/internal/repository/postgres"
	"github.com/GVaibhav92/Transacta/internal/router"
	"github.com/GVaibhav92/Transacta/internal/service"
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

	// Repositories
	userRepo := postgres.NewUserRepo(db)
	paymentRepo := postgres.NewPaymentRepo(db)

	// Services
	authService := service.NewAuthService(userRepo, cfg.JWT)
	paymentService := service.NewPaymentService(paymentRepo)

	// Handlers
	authHandler := handler.NewAuthHandler(authService)
	paymentHandler := handler.NewPaymentHandler(paymentService)

	// Router
	ginRouter := router.New(cfg.JWT.Secret, router.Handlers{
		Auth:    authHandler,
		Payment: paymentHandler,
	})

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
