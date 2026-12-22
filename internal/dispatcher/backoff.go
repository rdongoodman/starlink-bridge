package dispatcher

import (
	"context"
	"math/rand/v2"
	"time"
)

const maxRetryDelay = 3600 * time.Second

func retryDelay(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}
	shift := attempt
	if shift > 10 {
		shift = 10
	}
	d := time.Second << shift
	if d > maxRetryDelay {
		d = maxRetryDelay
	}
	return time.Duration(rand.Int64N(int64(d) + 1))
}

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