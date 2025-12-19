package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/mateus/rate-limiter-go/internal/limiter"
	"github.com/mateus/rate-limiter-go/internal/middleware"
)

func Router(rl *limiter.Limiter) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"message": "pong",
			"ts":      time.Now().Format(time.RFC3339Nano),
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	})

	return middleware.RateLimit(rl)(mux)
}
