package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/stretchr/testify/require"

	"github.com/mateus/rate-limiter-go/internal/limiter"
	"github.com/mateus/rate-limiter-go/internal/middleware"
	"github.com/mateus/rate-limiter-go/internal/store/redisstore"
)

func TestMiddlewareReturns429(t *testing.T) {
	mr := miniredis.RunT(t)
	store, err := redisstore.New(redisstore.Config{Addr: mr.Addr(), Prefix: "m:"})
	require.NoError(t, err)
	defer store.Close()

	rl := limiter.New(limiter.Config{
		LimitByIP:        true,
		IPRequestsPerSec: 1,
		IPBlockFor:       10 * time.Second,
	}, store)

	h := middleware.RateLimit(rl)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "http://example.com/ping", nil)
	req.RemoteAddr = "1.2.3.4:1111"

	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	require.Equal(t, http.StatusOK, rr.Code)

	rr2 := httptest.NewRecorder()
	h.ServeHTTP(rr2, req)
	require.Equal(t, http.StatusTooManyRequests, rr2.Code)
	require.Contains(t, rr2.Body.String(), "you have reached the maximum number of requests")
}
