package redisstore

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/mateus/rate-limiter-go/internal/limiter"
)

type Config struct {
	Addr     string
	Password string
	DB       int
	Prefix   string
}

type Store struct {
	rdb    *redis.Client
	prefix string
	script *redis.Script
}

var _ limiter.Store = (*Store)(nil)

func New(cfg Config) (*Store, error) {
	if cfg.Addr == "" {
		return nil, errors.New("redis addr is required")
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	// Lua script guarantees atomicity:
	// KEYS[1]=counter key, KEYS[2]=block key
	// ARGV[1]=window_ms, ARGV[2]=limit, ARGV[3]=block_ms
	//
	// Returns:
	//  0 => allowed
	//  1 => blocked (already blocked)
	//  2 => exceeded (just blocked)
	// plus extra: retryAfterMs
	lua := `
local counterKey = KEYS[1]
local blockKey   = KEYS[2]

local windowMs = tonumber(ARGV[1])
local limit    = tonumber(ARGV[2])
local blockMs  = tonumber(ARGV[3])

local blockTtl = redis.call("PTTL", blockKey)
if blockTtl and blockTtl > 0 then
  return {1, blockTtl}
end

-- If limit == 0, always block.
if limit == 0 then
  redis.call("PSETEX", blockKey, blockMs, "1")
  return {2, blockMs}
end

local count = redis.call("INCR", counterKey)
if count == 1 then
  redis.call("PEXPIRE", counterKey, windowMs)
end

if count > limit then
  redis.call("PSETEX", blockKey, blockMs, "1")
  return {2, blockMs}
end

local ttl = redis.call("PTTL", counterKey)
if not ttl or ttl < 0 then ttl = windowMs end
return {0, ttl}
`
	return &Store{
		rdb:    rdb,
		prefix: cfg.Prefix,
		script: redis.NewScript(lua),
	}, nil
}

func (s *Store) key(k string) string {
	return s.prefix + k
}

func (s *Store) AllowFixedWindow(ctx context.Context, key string, window time.Duration, limit int, blockFor time.Duration) (bool, time.Duration, int, error) {
	counterKey := s.key(key + ":cnt")
	blockKey := s.key(key + ":blk")

	res, err := s.script.Run(ctx, s.rdb,
		[]string{counterKey, blockKey},
		window.Milliseconds(),
		limit,
		blockFor.Milliseconds(),
	).Result()
	if err != nil {
		return false, 0, 0, err
	}

	arr, ok := res.([]any)
	if !ok || len(arr) < 2 {
		return false, 0, 0, errors.New("unexpected redis script result")
	}

	code, _ := arr[0].(int64)
	retryMs, _ := arr[1].(int64)

	switch code {
	case 0:
		return true, time.Duration(retryMs) * time.Millisecond, 0, nil
	case 1, 2:
		return false, time.Duration(retryMs) * time.Millisecond, 0, nil
	default:
		return false, 0, 0, errors.New("unknown redis script code")
	}
}

func (s *Store) Close() error {
	return s.rdb.Close()
}
