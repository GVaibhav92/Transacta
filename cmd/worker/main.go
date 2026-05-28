package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/GVaibhav92/Transacta/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	log.Printf("starting %s worker in %s mode", cfg.App.Name, cfg.App.Env)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	log.Println("worker ready — waiting for messages")
	log.Println("(RabbitMQ consumer will be wired in Phase 6)")

	sig := <-quit
	log.Printf("received signal %s, worker shutting down cleanly", sig)

	log.Println("worker stopped")
}
