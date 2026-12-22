package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealthzAndMetrics(t *testing.T) {
	t.Parallel()
	m := &metricsStore{}
	m.recordPoll(250*time.Millisecond, true, 3, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		if !m.healthy() {
			http.Error(w, "unhealthy", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("/metrics", m.handler())

	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("healthz: %d", rr.Code)
	}

	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rr.Code != http.StatusOK {
		t.Fatalf("metrics: %d", rr.Code)
	}
	if body := rr.Body.String(); body == "" || body[0] == '\n' {
		t.Fatalf("metrics body: %q", body)
	}
}

func TestHealthzUnhealthy(t *testing.T) {
	t.Parallel()
	m := &metricsStore{}
	m.recordPoll(0, false, 0, 0)
	if m.healthy() {
		t.Fatal("expected unhealthy")
	}
}