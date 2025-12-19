package limiter

import "time"

type TokenRule struct {
	RequestsPerSec int
	BlockFor       time.Duration
}

type Config struct {
	LimitByIP            bool
	LimitByToken         bool
	IPRequestsPerSec      int
	IPBlockFor           time.Duration
	TokenDefaultRPS      int
	TokenDefaultBlockFor time.Duration
	TokenRules           map[string]TokenRule
}

type Decision struct {
	Allowed     bool
	Identifier  string // e.g. "ip:1.2.3.4" or "token:abc"
	RetryAfter  time.Duration
	UsedRPS     int
	Window      time.Duration
	BlockFor    time.Duration
}
