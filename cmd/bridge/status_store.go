package main

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"starlink-bridge/internal/poller"
	"starlink-bridge/internal/resolver"
	"starlink-bridge/internal/state"
)

type statusStore struct {
	mu              sync.RWMutex
	silenceTimeout  time.Duration
	lastPollOK      bool
	lastPollAt      time.Time
	dlqDepth        int
	activeAlerts    int
	devices         map[string]*deviceStatus
}

type deviceStatus struct {
	deviceTypeKey   string
	lastSeen        time.Time
	lastKnownCodes  []int
	active          []resolver.ResolvedAlert
	silent          bool
	silentSince     time.Time
}

func newStatusStore(silence time.Duration) *statusStore {
	return &statusStore{
		silenceTimeout: silence,
		devices:        make(map[string]*deviceStatus),
	}
}

func (s *statusStore) recordPollFailure(dlq int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastPollOK = false
	s.dlqDepth = dlq
}

func (s *statusStore) recordCycle(
	batch poller.ParsedBatch,
	resolved resolver.Result,
	events []state.Event,
	dlq int,
) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := batch.FetchedAt.UTC()
	if now.IsZero() {
		now = time.Now().UTC()
	}
	s.lastPollOK = true
	s.lastPollAt = now
	s.dlqDepth = dlq
	s.activeAlerts = len(resolved.Alerts)

	present := make(map[string]struct{})
	alertsByDev := groupAlerts(resolved)

	for _, row := range batch.Rows {
		present[row.DeviceID] = struct{}{}
		ds := s.devices[row.DeviceID]
		if ds == nil {
			ds = &deviceStatus{}
			s.devices[row.DeviceID] = ds
		}
		ds.deviceTypeKey = row.DeviceTypeKey
		ds.lastSeen = unixOrBatch(row.UtcTimestampNs, now)
		ds.silent = false
		ds.active = append([]resolver.ResolvedAlert(nil), alertsByDev[row.DeviceID]...)
		ds.lastKnownCodes = codesFromAlerts(ds.active)
	}

	for id, ds := range s.devices {
		if _, ok := present[id]; ok {
			continue
		}
		if now.Sub(ds.lastSeen) >= s.silenceTimeout {
			ds.silent = true
			if ds.silentSince.IsZero() {
				ds.silentSince = ds.lastSeen.Add(s.silenceTimeout)
			}
			ds.active = nil
		}
	}

	for _, ev := range events {
		if ev.EventType != state.EventTerminalSilent {
			continue
		}
		ds := s.devices[ev.DeviceID]
		if ds == nil {
			ds = &deviceStatus{deviceTypeKey: ev.DeviceTypeKey}
			s.devices[ev.DeviceID] = ds
		}
		ds.silent = true
		ds.active = nil
		ds.lastKnownCodes = append([]int(nil), ev.LastKnownAlertCodes...)
	}
}

func (s *statusStore) setDLQDepth(depth int) {
	s.mu.Lock()
	s.dlqDepth = depth
	s.mu.Unlock()
}

func (s *statusStore) snapshot() statusView {
	s.mu.RLock()
	defer s.mu.RUnlock()

	view := statusView{
		Health:     "WAITING",
		HealthClass: "wait",
		LastPoll:   "—",
		DLQDepth:   s.dlqDepth,
		ActiveAlerts: s.activeAlerts,
	}
	if s.lastPollOK {
		view.Health = "OK"
		view.HealthClass = "ok"
	}
	if !s.lastPollAt.IsZero() {
		view.LastPoll = s.lastPollAt.Format(time.RFC3339)
	}

	view.TrackedDishes = len(s.devices)
	for id, ds := range s.devices {
		row := dishView{DeviceID: id, DeviceTypeKey: ds.deviceTypeKey}
		switch {
		case ds.silent:
			row.RowClass = "row-silent"
			row.StateLabel = "terminal.silent"
			row.Details = fmt.Sprintf("last_seen_at %s; last alerts: %s",
				ds.lastSeen.UTC().Format(time.RFC3339), formatCodes(ds.lastKnownCodes))
		case len(ds.active) > 0:
			row.RowClass = "row-active"
			row.StateLabel = "alert.opened"
			row.Details = formatActive(ds.active)
		default:
			row.RowClass = "row-healthy"
			row.StateLabel = "healthy"
			row.Details = "no active alerts"
		}
		view.Dishes = append(view.Dishes, row)
	}
	sort.Slice(view.Dishes, func(i, j int) bool {
		pi, pj := dishSortPriority(view.Dishes[i].RowClass), dishSortPriority(view.Dishes[j].RowClass)
		if pi != pj {
			return pi < pj
		}
		return view.Dishes[i].DeviceID < view.Dishes[j].DeviceID
	})
	return view
}

func dishSortPriority(rowClass string) int {
	switch rowClass {
	case "row-active":
		return 0
	case "row-silent":
		return 1
	default:
		return 2
	}
}