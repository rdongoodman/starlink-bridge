package poller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"
)

func TestPollTelemetrySuccess(t *testing.T) {
	t.Parallel()
	var telemetryCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "tok", "expires_in": 900})
			return
		}
		telemetryCalls.Add(1)
		if got := r.Header.Get("Authorization"); got != "Bearer tok" {
			t.Errorf("auth: %q", got)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"columnNamesByDeviceType": map[string]any{
					"u": []string{"DeviceType", "UtcTimestampNs", "DeviceId", "ActiveAlerts"},
				},
				"values": []any{[]any{"u", 1, "dev-1", []int{82}}},
			},
			"metadata": map[string]any{"enums": map[string]any{}},
		})
	}))
	t.Cleanup(srv.Close)

	tokens := NewTokenCache(srv.Client(), srv.URL+"/token")
	p := NewPoller(tokens, NewRateLimiter(100, time.Minute), srv.Client())
	p.telemetryURL = srv.URL + "/telemetry"

	linger := 0
	batch, err := p.Poll(context.Background(), TokenCredentials{ClientID: "c", ClientSecret: "s"}, PollOptions{MaxLingerMs: &linger})
	if err != nil {
		t.Fatal(err)
	}
	if len(batch.Rows) != 1 || batch.Rows[0].DeviceID != "dev-1" {
		t.Fatalf("batch: %+v", batch)
	}
}

func TestPollTelemetry401Refresh(t *testing.T) {
	t.Parallel()
	var tokFetch atomic.Int32
	var telCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/token" {
			n := tokFetch.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "tok-" + strconv.Itoa(int(n)),
				"expires_in":   900,
			})
			return
		}
		call := telCalls.Add(1)
		if call == 1 {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"columnNamesByDeviceType": map[string]any{"u": []string{"DeviceType", "UtcTimestampNs", "DeviceId", "ActiveAlerts"}},
				"values":                  []any{[]any{"u", 1, "dev-1", []int{}}},
			},
			"metadata": map[string]any{"enums": map[string]any{}},
		})
	}))
	t.Cleanup(srv.Close)

	tokens := NewTokenCache(srv.Client(), srv.URL+"/token")
	p := NewPoller(tokens, NewRateLimiter(100, time.Minute), srv.Client())
	p.telemetryURL = srv.URL + "/telemetry"

	linger := 0
	if _, err := p.Poll(context.Background(), TokenCredentials{ClientID: "c", ClientSecret: "s"}, PollOptions{MaxLingerMs: &linger}); err != nil {
		t.Fatal(err)
	}
	if telCalls.Load() != 2 {
		t.Fatalf("telemetry calls: %d", telCalls.Load())
	}
	if tokFetch.Load() < 2 {
		t.Fatalf("token fetches: %d", tokFetch.Load())
	}
}

func TestPollContextCanceled(t *testing.T) {
	t.Parallel()
	p := NewPoller(nil, NewRateLimiter(1, time.Minute), nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := p.Poll(ctx, TokenCredentials{ClientID: "c", ClientSecret: "s"}, PollOptions{})
	if err == nil {
		t.Fatal("expected error")
	}
}