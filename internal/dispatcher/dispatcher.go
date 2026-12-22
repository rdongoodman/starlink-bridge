package dispatcher

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"starlink-bridge/internal/state"
)

// Profile selects delivery format.
type Profile string

const (
	ProfileGeneric Profile = "generic"
	ProfileDiscord Profile = "discord"
)

// Destination is one outbound webhook target.
type Destination struct {
	ID         string
	Profile    Profile
	URL        string
	HMACSecret string
}

// Dispatcher delivers events with signing, retries, breaker, and DLQ.
type Dispatcher struct {
	client   *http.Client
	dlq      *DLQ
	maxRetry int
	breakers map[string]*CircuitBreaker
	mu       sync.Mutex
}

// New creates a dispatcher.
func New(dlq *DLQ, client *http.Client) *Dispatcher {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if dlq == nil {
		dlq = NewDLQ("")
	}
	return &Dispatcher{
		client:   client,
		dlq:      dlq,
		maxRetry: 5,
		breakers: make(map[string]*CircuitBreaker),
	}
}

// Send delivers one event to dest.
func (d *Dispatcher) Send(ctx context.Context, dest Destination, ev state.Event) error {
	br := d.breaker(dest.ID)
	if !br.AllowProbe() {
		return d.deadLetter(dest, ev, 0, 0, errors.New("circuit open"))
	}

	body, headers, err := d.encode(dest, ev)
	if err != nil {
		return err
	}
	ts := headers[headerTimestamp]

	var lastStatus int
	var lastErr error
	attempts := 0
	for attempt := 0; attempt < d.maxRetry; attempt++ {
		attempts = attempt + 1
		if err := ctx.Err(); err != nil {
			return err
		}
		if attempt > 0 {
			if err := sleepCtx(ctx, retryDelay(attempt)); err != nil {
				return err
			}
		}
		status, err := d.post(ctx, dest.URL, body, headers)
		lastStatus = status
		lastErr = err
		if err == nil && status >= 200 && status < 300 {
			br.record(true)
			return nil
		}
		if err != nil {
			lastErr = err
			br.record(false)
			continue
		}
		br.record(false)
		if permanentClientStatus(status) {
			break
		}
		if !retryableStatus(status) {
			break
		}
		_ = ts
	}
	return d.deadLetter(dest, ev, attempts, lastStatus, lastErr)
}

func (d *Dispatcher) encode(dest Destination, ev state.Event) ([]byte, map[string]string, error) {
	switch dest.Profile {
	case ProfileDiscord:
		body, err := discordPayload(ev)
		return body, map[string]string{"Content-Type": "application/json"}, err
	case ProfileGeneric:
		body, err := json.Marshal(ev)
		if err != nil {
			return nil, nil, err
		}
		if dest.HMACSecret == "" {
			return nil, nil, errors.New("dispatcher: missing HMAC secret")
		}
		ts := unixTimestamp(time.Now().UTC())
		headers := map[string]string{
			"Content-Type":     "application/json",
			headerTimestamp:    ts,
			headerEventID:      ev.EventID,
			headerSignature:    signHMAC(dest.HMACSecret, ts, body),
		}
		return body, headers, nil
	default:
		return nil, nil, fmt.Errorf("dispatcher: unknown profile %q", dest.Profile)
	}
}

func (d *Dispatcher) post(ctx context.Context, url string, body []byte, headers map[string]string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := d.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, nil
}

func (d *Dispatcher) breaker(id string) *CircuitBreaker {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.breakers[id] == nil {
		d.breakers[id] = &CircuitBreaker{}
	}
	return d.breakers[id]
}

func (d *Dispatcher) deadLetter(dest Destination, ev state.Event, attempts, status int, err error) error {
	msg := "delivery failed"
	if err != nil {
		msg = err.Error()
	}
	id, idErr := newDLQID()
	if idErr != nil {
		return idErr
	}
	rec := DLQRecord{
		DLQID:          id,
		DestinationID:  dest.ID,
		Attempts:       attempts,
		LastError:      msg,
		LastHTTPStatus: status,
		Event:          ev,
	}
	if appendErr := d.dlq.Append(rec); appendErr != nil {
		return appendErr
	}
	return fmt.Errorf("dispatcher: %s: %s", dest.ID, msg)
}