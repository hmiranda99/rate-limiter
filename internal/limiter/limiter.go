package limiter

import (
	"context"
	"net/http"
	"strings"
	"time"
)

const (
	TokenHeader = "API_KEY"
)

type Limiter struct {
	cfg   Config
	store Store
}

func New(cfg Config, store Store) *Limiter {
	return &Limiter{cfg: cfg, store: store}
}

func (l *Limiter) Close() error { return l.store.Close() }

func (l *Limiter) Decide(ctx context.Context, r *http.Request) (Decision, error) {
	// 1) Token overrides IP when enabled and present (and configured or default is set)
	if l.cfg.LimitByToken {
		token := strings.TrimSpace(r.Header.Get(TokenHeader))
		if token != "" {
			if rule, ok := l.cfg.TokenRules[token]; ok {
				return l.apply(ctx, "token:"+token, rule.RequestsPerSec, rule.BlockFor)
			}
			if l.cfg.TokenDefaultRPS > 0 {
				return l.apply(ctx, "token:"+token, l.cfg.TokenDefaultRPS, l.cfg.TokenDefaultBlockFor)
			}
			// token present but no rule and no default => fall back to IP
		}
	}

	// 2) IP based limiting
	if l.cfg.LimitByIP {
		ip := ClientIP(r)
		return l.apply(ctx, "ip:"+ip, l.cfg.IPRequestsPerSec, l.cfg.IPBlockFor)
	}

	// 3) If IP disabled but Token enabled, and no usable token was found => allow
	return Decision{Allowed: true, Identifier: "none", Window: time.Second}, nil
}

func (l *Limiter) apply(ctx context.Context, key string, rps int, blockFor time.Duration) (Decision, error) {
	// rps == 0 means "no requests allowed" (useful for disabling by token)
	allowed, retryAfter, _, err := l.store.AllowFixedWindow(ctx, key, time.Second, rps, blockFor)
	if err != nil {
		return Decision{}, err
	}
	return Decision{
		Allowed:    allowed,
		Identifier: key,
		RetryAfter: retryAfter,
		UsedRPS:    rps,
		Window:     time.Second,
		BlockFor:   blockFor,
	}, nil
}
