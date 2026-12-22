package poller

import (
	"context"
	"math/rand/v2"
	"time"
)

const maxBackoff = 30 * time.Second

func sleepCtx(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func backoff(ctx context.Context, attempt int) error {
	if attempt <= 0 {
		return nil
	}
	shift := attempt
	if shift > 5 {
		shift = 5
	}
	d := time.Second << shift
	if d > maxBackoff {
		d = maxBackoff
	}
	jitter := time.Duration(rand.Int64N(int64(d) + 1))
	return sleepCtx(ctx, jitter)
}

func parseRetryAfter(h string) time.Duration {
	if h == "" {
		return 0
	}
	if sec, err := time.ParseDuration(h + "s"); err == nil {
		return sec
	}
	return 0
}