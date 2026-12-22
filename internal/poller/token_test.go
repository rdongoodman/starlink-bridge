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

func TestBearerTokenFetchAndCache(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodPost {
			t.Errorf("method: got %s", r.Method)
		}
		if err := r.ParseForm(); err != nil {
			t.Fatal(err)
		}
		if r.Form.Get("grant_type") != "client_credentials" {
			t.Errorf("grant_type: got %q", r.Form.Get("grant_type"))
		}
		if r.Form.Get("client_id") != "cid" || r.Form.Get("client_secret") != "sec" {
			t.Fatal("unexpected credentials")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tok-" + strconv.Itoa(int(calls.Load())),
			"expires_in":   900,
		})
	}))
	t.Cleanup(srv.Close)

	cache := NewTokenCache(srv.Client(), srv.URL)
	cred := TokenCredentials{ClientID: "cid", ClientSecret: "sec"}
	ctx := context.Background()

	tok1, err := cache.BearerToken(ctx, cred)
	if err != nil {
		t.Fatal(err)
	}
	if tok1 != "tok-1" {
		t.Fatalf("first token: got %q", tok1)
	}

	tok2, err := cache.BearerToken(ctx, cred)
	if err != nil {
		t.Fatal(err)
	}
	if tok2 != tok1 {
		t.Fatalf("cached token changed: %q -> %q", tok1, tok2)
	}
	if calls.Load() != 1 {
		t.Fatalf("fetch calls: got %d want 1", calls.Load())
	}
}

func TestBearerTokenRefreshAfterInvalidate(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "tok-" + strconv.Itoa(int(calls.Load())),
			"expires_in":   900,
		})
	}))
	t.Cleanup(srv.Close)

	cache := NewTokenCache(srv.Client(), srv.URL)
	cred := TokenCredentials{ClientID: "cid", ClientSecret: "sec"}
	ctx := context.Background()

	if _, err := cache.BearerToken(ctx, cred); err != nil {
		t.Fatal(err)
	}
	cache.Invalidate()
	if _, err := cache.BearerToken(ctx, cred); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("fetch calls: got %d want 2", calls.Load())
	}
}

func TestBearerTokenExpiresBeforeReuse(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token": "fresh",
			"expires_in":   120,
		})
	}))
	t.Cleanup(srv.Close)

	cache := NewTokenCache(srv.Client(), srv.URL)
	cred := TokenCredentials{ClientID: "cid", ClientSecret: "sec"}

	cache.mu.Lock()
	cache.access = "stale"
	cache.expiresAt = time.Now().Add(-time.Second)
	cache.mu.Unlock()

	ctx := context.Background()
	tok, err := cache.BearerToken(ctx, cred)
	if err != nil {
		t.Fatal(err)
	}
	if tok != "fresh" {
		t.Fatalf("token: got %q", tok)
	}
}