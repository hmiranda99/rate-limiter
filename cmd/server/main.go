package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/mateus/rate-limiter-go/internal/config"
	"github.com/mateus/rate-limiter-go/internal/httpapi"
	"github.com/mateus/rate-limiter-go/internal/limiter"
	"github.com/mateus/rate-limiter-go/internal/store/redisstore"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.FromEnv()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	store, err := redisstore.New(redisstore.Config{
		Addr:     cfg.RedisAddr,
		Password: cfg.RedisPassword,
		DB:       cfg.RedisDB,
		Prefix:   cfg.RedisKeyPrefix,
	})
	if err != nil {
		log.Fatalf("redis init error: %v", err)
	}
	defer store.Close()

	rl := limiter.New(limiter.Config{
		LimitByIP:        cfg.LimitByIP,
		LimitByToken:     cfg.LimitByToken,
		IPRequestsPerSec: cfg.IPRequestsPerSec,
		IPBlockFor:       cfg.IPBlockFor,
		TokenDefaultRPS:  cfg.TokenDefaultRPS,
		TokenDefaultBlockFor: cfg.TokenDefaultBlockFor,
		TokenRules:       cfg.TokenRules,
	}, store)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           httpapi.Router(rl),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("server listening on http://localhost:8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Printf("shutting down...")
	_ = srv.Shutdown(ctx)
}
