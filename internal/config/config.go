package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/mateus/rate-limiter-go/internal/limiter"
)

// Env format for per-token rules:
// TOKEN_RULES="abc123=10,5m;vip=100,30s"
// meaning: token=RPS,blockFor
func parseTokenRules(raw string) (map[string]limiter.TokenRule, error) {
	rules := map[string]limiter.TokenRule{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return rules, nil
	}

	parts := strings.Split(raw, ";")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		kv := strings.SplitN(p, "=", 2)
		if len(kv) != 2 {
			return nil, fmt.Errorf("invalid TOKEN_RULES entry: %q", p)
		}
		token := strings.TrimSpace(kv[0])
		if token == "" {
			return nil, fmt.Errorf("invalid TOKEN_RULES token: %q", p)
		}
		val := strings.TrimSpace(kv[1])
		numDur := strings.SplitN(val, ",", 2)
		if len(numDur) != 2 {
			return nil, fmt.Errorf("invalid TOKEN_RULES value for %q: %q (expected RPS,blockFor)", token, val)
		}
		rps, err := strconv.Atoi(strings.TrimSpace(numDur[0]))
		if err != nil || rps < 0 {
			return nil, fmt.Errorf("invalid TOKEN_RULES RPS for %q: %q", token, numDur[0])
		}
		blockFor, err := time.ParseDuration(strings.TrimSpace(numDur[1]))
		if err != nil || blockFor < 0 {
			return nil, fmt.Errorf("invalid TOKEN_RULES block duration for %q: %q", token, numDur[1])
		}
		rules[token] = limiter.TokenRule{RequestsPerSec: rps, BlockFor: blockFor}
	}
	return rules, nil
}

type Config struct {
	LimitByIP            bool
	LimitByToken         bool
	IPRequestsPerSec      int
	IPBlockFor           time.Duration
	TokenDefaultRPS      int
	TokenDefaultBlockFor time.Duration
	TokenRules           map[string]limiter.TokenRule

	RedisAddr      string
	RedisPassword  string
	RedisDB        int
	RedisKeyPrefix string
}

func getenv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func getenvBool(key string, fallback bool) (bool, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("invalid bool %s=%q", key, v)
	}
	return b, nil
}

func getenvInt(key string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("invalid int %s=%q", key, v)
	}
	return i, nil
}

func getenvDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %s=%q", key, v)
	}
	return d, nil
}

func FromEnv() (Config, error) {
	var cfg Config
	var err error

	cfg.LimitByIP, err = getenvBool("LIMIT_BY_IP", true)
	if err != nil { return cfg, err }
	cfg.LimitByToken, err = getenvBool("LIMIT_BY_TOKEN", true)
	if err != nil { return cfg, err }

	cfg.IPRequestsPerSec, err = getenvInt("IP_RPS", 5)
	if err != nil { return cfg, err }
	cfg.IPBlockFor, err = getenvDuration("IP_BLOCK_FOR", 5*time.Minute)
	if err != nil { return cfg, err }

	cfg.TokenDefaultRPS, err = getenvInt("TOKEN_DEFAULT_RPS", 0) // 0 => only tokens listed in TOKEN_RULES
	if err != nil { return cfg, err }
	cfg.TokenDefaultBlockFor, err = getenvDuration("TOKEN_DEFAULT_BLOCK_FOR", cfg.IPBlockFor)
	if err != nil { return cfg, err }

	cfg.TokenRules, err = parseTokenRules(getenv("TOKEN_RULES", ""))
	if err != nil { return cfg, err }

	cfg.RedisAddr = getenv("REDIS_ADDR", "redis:6379")
	cfg.RedisPassword = getenv("REDIS_PASSWORD", "")
	cfg.RedisDB, err = getenvInt("REDIS_DB", 0)
	if err != nil { return cfg, err }
	cfg.RedisKeyPrefix = getenv("REDIS_KEY_PREFIX", "rl:")

	if !cfg.LimitByIP && !cfg.LimitByToken {
		return cfg, fmt.Errorf("at least one strategy must be enabled (LIMIT_BY_IP or LIMIT_BY_TOKEN)")
	}
	if cfg.IPRequestsPerSec < 0 || cfg.TokenDefaultRPS < 0 {
		return cfg, fmt.Errorf("RPS values must be >= 0")
	}

	return cfg, nil
}
