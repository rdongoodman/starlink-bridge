package dispatcher

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"starlink-bridge/internal/state"
)

func sampleEvent() state.Event {
	return state.Event{
		BridgeContractVersion: "1",
		EventType:             state.EventAlertOpened,
		EventID:               "11111111-1111-4111-8111-111111111111",
		OccurredAt:            "2025-01-01T00:00:00Z",
		DeviceID:              "dev-1",
		DeviceTypeKey:         "u",
		AlertCode:             82,
		AlertName:             "x",
		Known:                 true,
	}
}

func TestGenericHMACHeaders(t *testing.T) {
	t.Parallel()
	var auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get(headerSignature)
		if r.Header.Get(headerEventID) == "" || r.Header.Get(headerTimestamp) == "" {
			t.Fatal("missing headers")
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	d := New(NewDLQ(""), srv.Client())
	err := d.Send(context.Background(), Destination{
		ID: "g", Profile: ProfileGeneric, URL: srv.URL, HMACSecret: "secret",
	}, sampleEvent())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(auth, "sha256=") {
		t.Fatalf("sig: %q", auth)
	}
}

func TestRetryThenSuccess(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) < 2 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	d := New(NewDLQ(""), srv.Client())
	d.maxRetry = 4
	err := d.Send(context.Background(), Destination{
		ID: "g", Profile: ProfileGeneric, URL: srv.URL, HMACSecret: "secret",
	}, sampleEvent())
	if err != nil {
		t.Fatal(err)
	}
	if calls.Load() < 2 {
		t.Fatalf("calls: %d", calls.Load())
	}
}

func TestPermanent4xxDLQ(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	t.Cleanup(srv.Close)

	dlq := NewDLQ("")
	d := New(dlq, srv.Client())
	err := d.Send(context.Background(), Destination{
		ID: "g", Profile: ProfileGeneric, URL: srv.URL, HMACSecret: "secret",
	}, sampleEvent())
	if err == nil {
		t.Fatal("expected dlq error")
	}
	if dlq.Depth() != 1 {
		t.Fatalf("dlq depth: %d", dlq.Depth())
	}
}

func TestDiscordNoHMAC(t *testing.T) {
	t.Parallel()
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get(headerSignature) != "" {
			t.Fatal("discord must not use HMAC")
		}
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	d := New(NewDLQ(""), srv.Client())
	err := d.Send(context.Background(), Destination{
		ID: "discord", Profile: ProfileDiscord, URL: srv.URL,
	}, sampleEvent())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "Starlink alert opened") {
		t.Fatalf("body: %s", body)
	}
}

func TestCircuitOpensAfterFailures(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(srv.Close)

	dlq := NewDLQ("")
	d := New(dlq, srv.Client())
	d.maxRetry = 1
	dest := Destination{ID: "g", Profile: ProfileGeneric, URL: srv.URL, HMACSecret: "secret"}
	ev := sampleEvent()

	for i := 0; i < breakerFailures; i++ {
		_ = d.Send(context.Background(), dest, ev)
	}
	if !d.breaker("g").IsOpen() {
		t.Fatal("expected open circuit")
	}
	before := dlq.Depth()
	_ = d.Send(context.Background(), dest, ev)
	if dlq.Depth() != before+1 {
		t.Fatalf("circuit should bypass http and dlq: %d", dlq.Depth())
	}
}