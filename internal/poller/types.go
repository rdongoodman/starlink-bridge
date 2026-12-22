package poller

import (
	"encoding/json"
	"time"
)

// ParsedBatch is poller output for one successful telemetry POST (contracts §1.2–§1.3).
type ParsedBatch struct {
	FetchedAt time.Time
	Rows      []ParsedRow
	Metadata  json.RawMessage
}

// ParsedRow is one device observation from a batch.
type ParsedRow struct {
	DeviceTypeKey    string
	DeviceID         string
	UtcTimestampNs   int64
	ActiveAlertCodes []int
	Metadata         json.RawMessage
}

// PollOptions configures the telemetry POST body.
type PollOptions struct {
	BatchSize   *int
	MaxLingerMs *int
}

// PollerError is the normalized poller error shape (contracts §1.5).
type PollerError struct {
	ErrorClass string `json:"error_class"`
	HTTPStatus int    `json:"http_status"`
	Retryable  bool   `json:"retryable"`
	Message    string `json:"message"`
}

func (e *PollerError) Error() string {
	return e.Message
}