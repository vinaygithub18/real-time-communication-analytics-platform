package rate_limiter

import (
	"sync"
	"time"
)

// RateLimiter implements token bucket algorithm
type RateLimiter struct {
	tokens chan struct{}
	rate   time.Duration
	burst  int
	mutex  sync.Mutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rate time.Duration, burst int) *RateLimiter {
	rl := &RateLimiter{
		tokens: make(chan struct{}, burst),
		rate:   rate,
		burst:  burst,
	}

	// Fill the bucket initially
	for i := 0; i < burst; i++ {
		rl.tokens <- struct{}{}
	}

	// Start token refill goroutine
	go func() {
		ticker := time.NewTicker(rate)
		defer ticker.Stop()
		for range ticker.C {
			select {
			case rl.tokens <- struct{}{}:
			default:
			}
		}
	}()

	return rl
}

// Allow checks if a request is allowed
func (rl *RateLimiter) Allow() bool {
	select {
	case <-rl.tokens:
		return true
	default:
		return false
	}
}

// GetBurst returns the burst capacity
func (rl *RateLimiter) GetBurst() int {
	return rl.burst
}

// GetRate returns the token refill rate
func (rl *RateLimiter) GetRate() time.Duration {
	return rl.rate
}

// GetAvailableTokens returns the number of available tokens
func (rl *RateLimiter) GetAvailableTokens() int {
	return len(rl.tokens)
}
