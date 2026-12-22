package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type metricsStore struct {
	mu              sync.RWMutex
	lastPollLatency time.Duration
	lastPollOK      bool
	activeAlerts    int
	dlqDepth        int
}

func (m *metricsStore) recordPoll(latency time.Duration, ok bool, active int, dlq int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastPollLatency = latency
	m.lastPollOK = ok
	m.activeAlerts = active
	m.dlqDepth = dlq
}

func (m *metricsStore) healthy() bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastPollOK
}

func (m *metricsStore) handler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		m.mu.RLock()
		defer m.mu.RUnlock()
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprintf(w, "bridge_poll_latency_ms %.0f\n", m.lastPollLatency.Seconds()*1000)
		fmt.Fprintf(w, "bridge_active_alerts %d\n", m.activeAlerts)
		fmt.Fprintf(w, "bridge_dlq_depth %d\n", m.dlqDepth)
		fmt.Fprintf(w, "bridge_last_poll_ok %t\n", m.lastPollOK)
	}
}