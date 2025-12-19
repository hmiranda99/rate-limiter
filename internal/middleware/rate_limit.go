package middleware

import (
	"context"
	"net/http"
	"strconv"

	"github.com/mateus/rate-limiter-go/internal/limiter"
)

const exceededMessage = "you have reached the maximum number of requests or actions allowed within a certain time frame"

func RateLimit(rl *limiter.Limiter) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			decision, err := rl.Decide(r.Context(), r)
			if err != nil {
				// Fail-open vs fail-closed is a product decision.
				// Here we fail-closed to avoid unlimited traffic when Redis is down.
				http.Error(w, "rate limiter error", http.StatusServiceUnavailable)
				return
			}

			if decision.Allowed {
				next.ServeHTTP(w, r)
				return
			}

			// RFC suggests Retry-After can be seconds or HTTP date.
			// We'll return seconds.
			retrySeconds := int(decision.RetryAfter.Seconds())
			if retrySeconds < 0 {
				retrySeconds = 0
			}
			w.Header().Set("Retry-After", strconv.Itoa(retrySeconds))
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(exceededMessage))

			_ = context.Canceled // keep import future-proof
		})
	}
}
