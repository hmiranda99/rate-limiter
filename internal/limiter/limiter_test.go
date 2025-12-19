package limiter_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	miniredis "github.com/alicebob/miniredis/v2"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"

	"github.com/mateus/rate-limiter-go/internal/limiter"
	"github.com/mateus/rate-limiter-go/internal/store/redisstore"
)

func TestTokenOverridesIP(t *testing.T) {
	mr := miniredis.RunT(t)

	store, err := redisstore.New(redisstore.Config{Addr: mr.Addr(), Prefix: "t:"})
	require.NoError(t, err)
	defer store.Close()

	rl := limiter.New(limiter.Config{
		LimitByIP:        true,
		LimitByToken:     true,
		IPRequestsPerSec: 1,
		IPBlockFor:       1 * time.Minute,
		TokenRules: map[string]limiter.TokenRule{
			"vip": {RequestsPerSec: 3, BlockFor: 1 * time.Minute},
		},
	}, store)

	req := httptest.NewRequest(http.MethodGet, "http://example.com/ping", nil)
	req.RemoteAddr = "192.168.0.10:1234"
	req.Header.Set(limiter.TokenHeader, "vip")

	ctx := context.Background()
	// allowed 3 times...
	for i := 0; i < 3; i++ {
		d, err := rl.Decide(ctx, req)
		require.NoError(t, err)
		require.True(t, d.Allowed)
		require.Equal(t, "token:vip", d.Identifier)
	}
	// 4th should block
	d, err := rl.Decide(ctx, req)
	require.NoError(t, err)
	require.False(t, d.Allowed)
	require.Greater(t, d.RetryAfter, time.Duration(0))
}

func TestIPLimitAndBlock(t *testing.T) {
	mr := miniredis.RunT(t)

	store, err := redisstore.New(redisstore.Config{Addr: mr.Addr(), Prefix: "t:"})
	require.NoError(t, err)
	defer store.Close()

	rl := limiter.New(limiter.Config{
		LimitByIP:        true,
		LimitByToken:     false,
		IPRequestsPerSec: 2,
		IPBlockFor:       5 * time.Second,
	}, store)

	req := httptest.NewRequest(http.MethodGet, "http://example.com/ping", nil)
	req.RemoteAddr = "10.0.0.1:9999"

	ctx := context.Background()

	// 2 allowed
	for i := 0; i < 2; i++ {
		d, err := rl.Decide(ctx, req)
		require.NoError(t, err)
		require.True(t, d.Allowed)
	}

	// 3rd blocks
	d, err := rl.Decide(ctx, req)
	require.NoError(t, err)
	require.False(t, d.Allowed)

	// Still blocked even if we "wait" less than blockFor (miniredis time travel)
	mr.FastForward(2 * time.Second)
	d, err = rl.Decide(ctx, req)
	require.NoError(t, err)
	require.False(t, d.Allowed)

	// After blockFor, allowed again
	mr.FastForward(4 * time.Second)
	d, err = rl.Decide(ctx, req)
	require.NoError(t, err)
	require.True(t, d.Allowed)
}

func TestDotenvDoesNotBreak(t *testing.T) {
	// Just ensures dependency is present; config tests are separate.
	_ = godotenv.Overload()
}
