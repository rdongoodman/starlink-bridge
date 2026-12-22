package dispatcher

import "testing"

func TestCircuitBreakerOpens(t *testing.T) {
	t.Parallel()
	b := &CircuitBreaker{}
	for i := 0; i < breakerFailures-1; i++ {
		b.record(false)
	}
	if b.IsOpen() {
		t.Fatal("too early")
	}
	b.record(false)
	if !b.IsOpen() {
		t.Fatal("expected open")
	}
	b.record(true)
	if b.IsOpen() {
		t.Fatal("success should close")
	}
}