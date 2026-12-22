package poller

import (
	"context"
	"testing"
	"time"
)

func TestRateLimiterCapacity(t *testing.T) {
	t.Parallel()
	lim := NewRateLimiter(2, 200*time.Millisecond)
	ctx := context.Background()
	if err := lim.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if err := lim.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if err := lim.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	if elapsed := time.Since(start); elapsed < 50*time.Millisecond {
		t.Fatalf("expected throttle, got %v", elapsed)
	}
}