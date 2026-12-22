package poller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// TokenCredentials are Starlink OAuth client credentials (env-loaded by caller).
type TokenCredentials struct {
	ClientID     string
	ClientSecret string
}

// TokenCache stores a bearer token until near expiry (contracts §1.4).
type TokenCache struct {
	client  *http.Client
	baseURL string

	mu        sync.Mutex
	access    string
	expiresAt time.Time
}

// NewTokenCache creates a cache that fetches from TokenURL() unless baseURL is non-empty.
func NewTokenCache(client *http.Client, baseURL string) *TokenCache {
	if client == nil {
		client = http.DefaultClient
	}
	if baseURL == "" {
		baseURL = TokenURL()
	}
	return &TokenCache{client: client, baseURL: baseURL}
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int64  `json:"expires_in"`
}

// BearerToken returns a valid access token, refreshing when missing or near expiry.
func (c *TokenCache) BearerToken(ctx context.Context, cred TokenCredentials) (string, error) {
	if cred.ClientID == "" || cred.ClientSecret == "" {
		return "", errors.New("poller: missing STARLINK client credentials")
	}

	c.mu.Lock()
	if c.access != "" && time.Now().Before(c.expiresAt) {
		tok := c.access
		c.mu.Unlock()
		return tok, nil
	}
	c.mu.Unlock()

	tok, exp, err := c.fetchToken(ctx, cred)
	if err != nil {
		return "", err
	}

	c.mu.Lock()
	c.access = tok
	c.expiresAt = exp
	c.mu.Unlock()
	return tok, nil
}

// Invalidate clears the cached token (e.g. after telemetry 401).
func (c *TokenCache) Invalidate() {
	c.mu.Lock()
	c.access = ""
	c.expiresAt = time.Time{}
	c.mu.Unlock()
}

func (c *TokenCache) fetchToken(ctx context.Context, cred TokenCredentials) (string, time.Time, error) {
	form := url.Values{}
	form.Set("client_id", cred.ClientID)
	form.Set("client_secret", cred.ClientSecret)
	form.Set("grant_type", "client_credentials")

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", time.Time{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", time.Time{}, err
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", time.Time{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return "", time.Time{}, fmt.Errorf("poller: token request HTTP %d", resp.StatusCode)
	}

	var tr tokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", time.Time{}, err
	}
	if tr.AccessToken == "" {
		return "", time.Time{}, errors.New("poller: empty access_token in response")
	}

	ttl := tr.ExpiresIn
	if ttl <= 0 {
		ttl = 900
	}
	// Refresh slightly before expiry (~15m token per contract).
	exp := time.Now().Add(time.Duration(ttl-60) * time.Second)
	return tr.AccessToken, exp, nil
}