package state

import (
	"time"

	"starlink-bridge/internal/poller"
	"starlink-bridge/internal/resolver"
)

// Engine computes transition events from resolver output (contracts §3).
type Engine struct {
	cfg      Config
	pollSeq  int
	devices  map[string]*deviceState
	clock    func() time.Time
}

// NewEngine builds state tracking with cfg defaults when zero.
func NewEngine(cfg Config) *Engine {
	if cfg.FlapOpenPolls <= 0 {
		cfg.FlapOpenPolls = DefaultConfig().FlapOpenPolls
	}
	if cfg.FlapClearPolls <= 0 {
		cfg.FlapClearPolls = DefaultConfig().FlapClearPolls
	}
	if cfg.SilenceTimeout <= 0 {
		cfg.SilenceTimeout = DefaultConfig().SilenceTimeout
	}
	return &Engine{
		cfg:     cfg,
		devices: make(map[string]*deviceState),
		clock:   time.Now,
	}
}

// ProcessPoll ingests one parsed batch and returns edge transitions only.
func (e *Engine) ProcessPoll(batch poller.ParsedBatch, resolved resolver.Result) ([]Event, error) {
	e.pollSeq++
	now := e.clock()
	if !batch.FetchedAt.IsZero() {
		now = batch.FetchedAt.UTC()
	}

	present := e.observeRows(batch, now)
	active := groupActive(resolved)

	var out []Event
	for _, rm := range resolved.Remaps {
		evs, err := e.applyRemap(now, rm)
		if err != nil {
			return nil, err
		}
		out = append(out, evs...)
	}

	for devID := range present {
		evs, err := e.applyDevicePresent(now, devID, active[devID])
		if err != nil {
			return nil, err
		}
		out = append(out, evs...)
	}

	for devID, ds := range e.devices {
		if present[devID] {
			continue
		}
		e.resetPendingOpens(ds)
		ev, err := e.maybeSilent(now, devID, ds)
		if err != nil {
			return nil, err
		}
		if ev != nil {
			out = append(out, *ev)
		}
	}
	return out, nil
}

func (e *Engine) resetPendingOpens(ds *deviceState) {
	for _, tr := range ds.alerts {
		if !tr.confirmed {
			tr.openStreak = 0
			tr.firstSeen = time.Time{}
		}
	}
}

func (e *Engine) observeRows(batch poller.ParsedBatch, now time.Time) map[string]bool {
	present := make(map[string]bool)
	for _, row := range batch.Rows {
		present[row.DeviceID] = true
		ds := e.device(row.DeviceID)
		ds.seen = true
		ds.deviceTypeKey = row.DeviceTypeKey
		if row.UtcTimestampNs > 0 {
			ds.lastSeenAt = time.Unix(0, row.UtcTimestampNs).UTC()
		} else if !batch.FetchedAt.IsZero() {
			ds.lastSeenAt = batch.FetchedAt.UTC()
		} else {
			ds.lastSeenAt = now
		}
		ds.silentActive = false
	}
	return present
}

func (e *Engine) device(id string) *deviceState {
	if e.devices[id] == nil {
		e.devices[id] = newDeviceState()
	}
	return e.devices[id]
}

func groupActive(resolved resolver.Result) map[string][]resolver.ResolvedAlert {
	out := make(map[string][]resolver.ResolvedAlert)
	for _, a := range resolved.Alerts {
		out[a.DeviceID] = append(out[a.DeviceID], a)
	}
	return out
}