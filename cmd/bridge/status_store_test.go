package main

import (
	"testing"
	"time"

	"starlink-bridge/internal/poller"
	"starlink-bridge/internal/resolver"
	"starlink-bridge/internal/state"
)

func TestStatusStoreSnapshot(t *testing.T) {
	t.Parallel()

	pollAt := time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)
	store := newStatusStore(5 * time.Minute)

	view := store.snapshot()
	if view.Health != "WAITING" || view.TrackedDishes != 0 {
		t.Fatalf("initial: health=%q dishes=%d", view.Health, view.TrackedDishes)
	}

	batch := poller.ParsedBatch{
		FetchedAt: pollAt,
		Rows: []poller.ParsedRow{
			{DeviceID: "d-ok", DeviceTypeKey: "ut", UtcTimestampNs: pollAt.UnixNano()},
			{DeviceID: "d-red", DeviceTypeKey: "ut", UtcTimestampNs: pollAt.UnixNano()},
		},
	}
	resolved := resolver.Result{
		Alerts: []resolver.ResolvedAlert{
			{DeviceID: "d-red", DeviceTypeKey: "ut", AlertCode: 7, AlertName: "thermal", Known: true},
		},
	}
	store.recordCycle(batch, resolved, nil, 2)

	view = store.snapshot()
	if view.Health != "OK" || view.LastPoll != pollAt.Format(time.RFC3339) {
		t.Fatalf("after poll: health=%q last=%q", view.Health, view.LastPoll)
	}
	if view.TrackedDishes != 2 || view.ActiveAlerts != 1 || view.DLQDepth != 2 {
		t.Fatalf("counts: dishes=%d alerts=%d dlq=%d", view.TrackedDishes, view.ActiveAlerts, view.DLQDepth)
	}
	byID := map[string]dishView{}
	for _, row := range view.Dishes {
		byID[row.DeviceID] = row
	}
	if byID["d-red"].RowClass != "row-active" || byID["d-ok"].RowClass != "row-healthy" {
		t.Fatalf("rows: red=%q ok=%q", byID["d-red"].RowClass, byID["d-ok"].RowClass)
	}
	if byID["d-red"].Details == "" {
		t.Fatal("expected alert details on red row")
	}

	silentBatch := poller.ParsedBatch{
		FetchedAt: pollAt.Add(10 * time.Minute),
		Rows:      []poller.ParsedRow{{DeviceID: "d-ok", DeviceTypeKey: "ut", UtcTimestampNs: pollAt.UnixNano()}},
	}
	store.recordCycle(silentBatch, resolver.Result{}, nil, 0)
	view = store.snapshot()
	if by := findDish(view, "d-red"); by == nil || by.RowClass != "row-silent" {
		t.Fatalf("missing dish d-red silent: %+v", by)
	}

	store.recordPollFailure(9)
	view = store.snapshot()
	if view.Health != "WAITING" || view.DLQDepth != 9 {
		t.Fatalf("failure: health=%q dlq=%d", view.Health, view.DLQDepth)
	}

	store.recordCycle(batch, resolved, []state.Event{
		{
			EventType:           state.EventTerminalSilent,
			DeviceID:            "d-missing",
			DeviceTypeKey:       "ut",
			LastKnownAlertCodes: []int{3, 4},
		},
	}, 1)
	view = store.snapshot()
	if row := findDish(view, "d-missing"); row == nil || row.RowClass != "row-silent" {
		t.Fatalf("event silent row: %+v", row)
	}
}

func findDish(view statusView, id string) *dishView {
	for i := range view.Dishes {
		if view.Dishes[i].DeviceID == id {
			return &view.Dishes[i]
		}
	}
	return nil
}