package dispatcher

import (
	"encoding/json"
	"os"
	"sync"
	"time"

	"starlink-bridge/internal/state"
)

// DLQRecord is one dead-letter line (contracts §4.5).
type DLQRecord struct {
	DLQID           string       `json:"dlq_id"`
	DestinationID   string       `json:"destination_id"`
	EnqueuedAt      string       `json:"enqueued_at"`
	Attempts        int          `json:"attempts"`
	LastError       string       `json:"last_error"`
	LastHTTPStatus  int          `json:"last_http_status"`
	Event           state.Event  `json:"event"`
}

// DLQ appends replayable JSON lines.
type DLQ struct {
	mu    sync.Mutex
	path  string
	depth int
}

// NewDLQ targets path (empty disables persistence but still counts depth).
func NewDLQ(path string) *DLQ {
	return &DLQ{path: path}
}

// Depth returns queued records since process start.
func (q *DLQ) Depth() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.depth
}

// Append stores a failed delivery.
func (q *DLQ) Append(rec DLQRecord) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.depth++
	if q.path == "" {
		return nil
	}
	f, err := os.OpenFile(q.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	if rec.EnqueuedAt == "" {
		rec.EnqueuedAt = time.Now().UTC().Format(time.RFC3339)
	}
	return json.NewEncoder(f).Encode(rec)
}