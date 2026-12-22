package dispatcher

import "sync"

const (
	breakerWindow   = 10
	breakerFailures = 5
)

// CircuitBreaker tracks per-destination delivery health (contracts §4.4).
type CircuitBreaker struct {
	mu      sync.Mutex
	history []bool // true = success
	open    bool
}

func (b *CircuitBreaker) record(success bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.history = append(b.history, success)
	if len(b.history) > breakerWindow {
		b.history = b.history[len(b.history)-breakerWindow:]
	}
	if success {
		b.open = false
		return
	}
	fail := 0
	for _, ok := range b.history {
		if !ok {
			fail++
		}
	}
	if fail >= breakerFailures {
		b.open = true
	}
}

func (b *CircuitBreaker) IsOpen() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.open
}

func (b *CircuitBreaker) AllowProbe() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return !b.open
}