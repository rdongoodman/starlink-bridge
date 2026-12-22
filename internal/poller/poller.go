package poller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const defaultMaxRetries = 5

// Poller performs telemetry stream POSTs (contracts §1).
type Poller struct {
	client       *http.Client
	tokens       *TokenCache
	limiter      *RateLimiter
	telemetryURL string
	maxRetries   int
}

// NewPoller wires dependencies for telemetry polling.
func NewPoller(tokens *TokenCache, limiter *RateLimiter, client *http.Client) *Poller {
	if limiter == nil {
		limiter = DefaultRateLimiter()
	}
	if client == nil {
		client = &http.Client{Timeout: 70 * time.Second}
	}
	return &Poller{
		client:       client,
		tokens:       tokens,
		limiter:      limiter,
		telemetryURL: TelemetryURL(),
		maxRetries:   defaultMaxRetries,
	}
}

// Poll fetches and parses one telemetry batch.
func (p *Poller) Poll(ctx context.Context, cred TokenCredentials, opts PollOptions) (ParsedBatch, error) {
	if err := p.limiter.Wait(ctx); err != nil {
		return ParsedBatch{}, err
	}

	var lastErr error
	for attempt := 0; attempt < p.maxRetries; attempt++ {
		if err := ctx.Err(); err != nil {
			return ParsedBatch{}, err
		}
		if attempt > 0 {
			if err := backoff(ctx, attempt); err != nil {
				return ParsedBatch{}, err
			}
		}
		batch, err := p.fetchBatch(ctx, cred, opts)
		if err == nil {
			batch.FetchedAt = time.Now().UTC()
			return batch, nil
		}
		lastErr = err
		pe, ok := asPollerError(err)
		if !ok || !pe.Retryable {
			return ParsedBatch{}, err
		}
	}
	if lastErr == nil {
		lastErr = errors.New("poller: telemetry retries exhausted")
	}
	return ParsedBatch{}, lastErr
}

func (p *Poller) fetchBatch(ctx context.Context, cred TokenCredentials, opts PollOptions) (ParsedBatch, error) {
	for authTry := 0; authTry < 2; authTry++ {
		token, err := p.tokens.BearerToken(ctx, cred)
		if err != nil {
			return ParsedBatch{}, fmt.Errorf("poller: token: %w", err)
		}
		body, status, retryAfter, err := p.postTelemetry(ctx, token, opts)
		if err != nil {
			return ParsedBatch{}, newPollerNetworkError(err)
		}
		switch status {
		case http.StatusOK:
			return parseTelemetryResponse(body)
		case http.StatusUnauthorized:
			p.tokens.Invalidate()
			if authTry == 0 {
				continue
			}
			return ParsedBatch{}, newPollerHTTPError(status, "telemetry unauthorized after token refresh")
		case http.StatusTooManyRequests:
			pe := newPollerHTTPError(status, "telemetry HTTP 429")
			if retryAfter > 0 {
				if err := sleepCtx(ctx, retryAfter); err != nil {
					return ParsedBatch{}, err
				}
			}
			return ParsedBatch{}, pe
		default:
			return ParsedBatch{}, newPollerHTTPError(status, fmt.Sprintf("telemetry HTTP %d", status))
		}
	}
	return ParsedBatch{}, errors.New("poller: auth retry exhausted")
}

func (p *Poller) postTelemetry(ctx context.Context, token string, opts PollOptions) ([]byte, int, time.Duration, error) {
	payload := map[string]int{}
	if opts.BatchSize != nil {
		payload["batchSize"] = *opts.BatchSize
	}
	if opts.MaxLingerMs != nil {
		payload["maxLingerMs"] = *opts.MaxLingerMs
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, 0, 0, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.telemetryURL, bytes.NewReader(raw))
	if err != nil {
		return nil, 0, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := p.client.Do(req)
	if err != nil {
		return nil, 0, 0, err
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, 0, 0, err
	}
	retry := parseRetryAfter(resp.Header.Get("Retry-After"))
	if retry == 0 {
		if v := resp.Header.Get("Retry-After"); v != "" {
			if sec, err := strconv.Atoi(v); err == nil {
				retry = time.Duration(sec) * time.Second
			}
		}
	}
	return body, resp.StatusCode, retry, nil
}