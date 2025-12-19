package memorystore

import (
	"context"
	"sync"
	"time"

	"github.com/mateus/rate-limiter-go/internal/limiter"
)

// Memory store is useful for local tests or as an example of the Strategy pattern.
// It is NOT used by default in this challenge (Redis is required).
type Store struct {
	mu      sync.Mutex
	counter map[string]windowCounter
	blocked map[string]time.Time
}

type windowCounter struct {
	count int
	reset time.Time
}

var _ limiter.Store = (*Store)(nil)

func New() *Store {
	return &Store{
		counter: map[string]windowCounter{},
		blocked: map[string]time.Time{},
	}
}

func (s *Store) AllowFixedWindow(ctx context.Context, key string, window time.Duration, limit int, blockFor time.Duration) (bool, time.Duration, int, error) {
	_ = ctx
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()

	if until, ok := s.blocked[key]; ok {
		if now.Before(until) {
			return false, time.Until(until), 0, nil
		}
		delete(s.blocked, key)
	}

	if limit == 0 {
		s.blocked[key] = now.Add(blockFor)
		return false, blockFor, 0, nil
	}

	wc := s.counter[key]
	if wc.reset.IsZero() || now.After(wc.reset) {
		wc = windowCounter{count: 0, reset: now.Add(window)}
	}

	wc.count++
	s.counter[key] = wc

	if wc.count > limit {
		s.blocked[key] = now.Add(blockFor)
		return false, blockFor, wc.count, nil
	}

	return true, time.Until(wc.reset), wc.count, nil
}

func (s *Store) Close() error { return nil }
