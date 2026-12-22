package poller

import (
	"context"
	"sync"
	"time"
)

// RateLimiter enforces a sliding cap on telemetry POSTs (contracts §1 account limit).
type RateLimiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	start  time.Time
	used   int
}

// DefaultRateLimiter allows 230 POSTs per rolling minute (safety margin under 250).
func DefaultRateLimiter() *RateLimiter {
	return NewRateLimiter(230, time.Minute)
}

// NewRateLimiter creates a limiter with max requests per window.
func NewRateLimiter(max int, window time.Duration) *RateLimiter {
	if max <= 0 {
		max = 1
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimiter{max: max, window: window, start: time.Now()}
}

// Wait blocks until a request slot is available or ctx is canceled.
func (r *RateLimiter) Wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		wait := r.reserve()
		if wait <= 0 {
			return nil
		}
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return ctx.Err()
		case <-t.C:
		}
	}
}

func (r *RateLimiter) reserve() time.Duration {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now()
	if elapsed := now.Sub(r.start); elapsed >= r.window {
		r.start = now
		r.used = 0
	}
	if r.used < r.max {
		r.used++
		return 0
	}
	return r.window - now.Sub(r.start)
}