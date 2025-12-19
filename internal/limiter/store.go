package limiter

import (
	"context"
	"time"
)

type Store interface {
	// AllowFixedWindow:
	// - window is typically 1s (req/s).
	// - limit is max requests allowed within that window.
	// - if exceeded, blocks for blockFor duration.
	// Returns allowed, retryAfter (0 if allowed), and currentCount (for observability).
	AllowFixedWindow(ctx context.Context, key string, window time.Duration, limit int, blockFor time.Duration) (allowed bool, retryAfter time.Duration, currentCount int, err error)
	Close() error
}
