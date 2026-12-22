package dispatcher

import (
	"os"
	"path/filepath"
	"testing"

	"starlink-bridge/internal/state"
)

func TestDLQAppendFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "dlq.jsonl")
	q := NewDLQ(path)
	rec := DLQRecord{
		DLQID:         "id-1",
		DestinationID: "dest",
		Attempts:      3,
		LastError:     "fail",
		Event:         state.Event{EventID: "e1"},
	}
	if err := q.Append(rec); err != nil {
		t.Fatal(err)
	}
	if q.Depth() != 1 {
		t.Fatal()
	}
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		t.Fatal(err)
	}
}