package state

import (
	"time"

	"starlink-bridge/internal/resolver"
)

func (e *Engine) applyDevicePresent(now time.Time, devID string, alerts []resolver.ResolvedAlert) ([]Event, error) {
	ds := e.device(devID)
	if len(alerts) > 0 && alerts[0].DeviceTypeKey != "" {
		ds.deviceTypeKey = alerts[0].DeviceTypeKey
	}
	activeCodes := make(map[int]resolver.ResolvedAlert, len(alerts))
	codesSnapshot := make([]int, 0, len(alerts))
	for _, a := range alerts {
		activeCodes[a.AlertCode] = a
		codesSnapshot = append(codesSnapshot, a.AlertCode)
	}
	ds.lastCodes = codesSnapshot

	var out []Event
	for code, ra := range activeCodes {
		tr := ds.track(code)
		tr.clearStreak = 0
		if tr.firstSeen.IsZero() {
			tr.firstSeen = now
		}
		tr.lastSeen = now
		tr.name = ra.AlertName
		tr.known = ra.Known

		if tr.confirmed {
			continue
		}
		tr.openStreak++
		if tr.openStreak < e.cfg.FlapOpenPolls {
			continue
		}
		tr.confirmed = true
		ev, err := e.mkOpened(now, ra, tr.firstSeen, now)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
	}

	for code, tr := range ds.alerts {
		if _, ok := activeCodes[code]; ok {
			continue
		}
		if !tr.confirmed {
			tr.openStreak = 0
			tr.firstSeen = time.Time{}
			continue
		}
		tr.clearStreak++
		if tr.clearStreak < e.cfg.FlapClearPolls {
			continue
		}
		ev, err := e.mkCleared(now, devID, ds.deviceTypeKey, code, tr)
		if err != nil {
			return nil, err
		}
		out = append(out, ev)
		delete(ds.alerts, code)
	}
	return out, nil
}

func (e *Engine) applyRemap(now time.Time, rm resolver.AlertRemap) ([]Event, error) {
	ds := e.device(rm.DeviceID)
	tr := ds.track(rm.AlertCode)
	ds.deviceTypeKey = rm.DeviceTypeKey

	var out []Event
	oldName := tr.name
	if oldName == "" {
		oldName = rm.OldName
	}
	if oldName != "" && oldName != rm.NewName {
		oldTrack := *tr
		oldTrack.name = oldName
		cleared, err := e.mkCleared(now, rm.DeviceID, rm.DeviceTypeKey, rm.AlertCode, &oldTrack)
		if err != nil {
			return nil, err
		}
		out = append(out, cleared)
	}

	first := tr.firstSeen
	if first.IsZero() {
		first = now
	}
	tr.name = rm.NewName
	tr.known = rm.Known
	tr.lastSeen = now
	tr.firstSeen = first
	tr.confirmed = true
	tr.openStreak = e.cfg.FlapOpenPolls
	tr.clearStreak = 0

	opened, err := e.mkOpenedAt(now, rm.DeviceID, rm.DeviceTypeKey, rm.AlertCode, rm.NewName, rm.Known, first, now)
	if err != nil {
		return nil, err
	}
	out = append(out, opened)
	return out, nil
}

func (e *Engine) maybeSilent(now time.Time, devID string, ds *deviceState) (*Event, error) {
	if !ds.seen {
		return nil, nil
	}
	if now.Sub(ds.lastSeenAt) < e.cfg.SilenceTimeout {
		return nil, nil
	}
	if ds.silentActive {
		return nil, nil
	}
	ds.silentActive = true
	ds.silentSince = ds.lastSeenAt.Add(e.cfg.SilenceTimeout)

	id, err := newEventID()
	if err != nil {
		return nil, err
	}
	timeout := int(e.cfg.SilenceTimeout / time.Second)
	return &Event{
		BridgeContractVersion: ContractVersion,
		EventType:             EventTerminalSilent,
		EventID:               id,
		OccurredAt:            rfc3339(now),
		DeviceID:              devID,
		DeviceTypeKey:         ds.deviceTypeKey,
		AccountPollSeq:        e.pollSeq,
		LastSeenAt:            rfc3339(ds.lastSeenAt),
		SilentSince:           rfc3339(ds.silentSince),
		TimeoutSec:            timeout,
		LastKnownAlertCodes:   append([]int(nil), ds.lastCodes...),
	}, nil
}

func (e *Engine) mkOpened(now time.Time, ra resolver.ResolvedAlert, first, confirmed time.Time) (Event, error) {
	return e.mkOpenedAt(now, ra.DeviceID, ra.DeviceTypeKey, ra.AlertCode, ra.AlertName, ra.Known, first, confirmed)
}

func (e *Engine) mkOpenedAt(now time.Time, devID, typeKey string, code int, name string, known bool, first, confirmed time.Time) (Event, error) {
	id, err := newEventID()
	if err != nil {
		return Event{}, err
	}
	return Event{
		BridgeContractVersion: ContractVersion,
		EventType:             EventAlertOpened,
		EventID:               id,
		OccurredAt:            rfc3339(now),
		DeviceID:              devID,
		DeviceTypeKey:         typeKey,
		AccountPollSeq:        e.pollSeq,
		AlertCode:             code,
		AlertName:             name,
		Known:                 known,
		SuggestedAction:       suggestedActionForEvent(name, known),
		FirstSeenAt:           rfc3339(first),
		ConfirmedAt:           rfc3339(confirmed),
	}, nil
}

func (e *Engine) mkCleared(now time.Time, devID, typeKey string, code int, tr *alertTrack) (Event, error) {
	id, err := newEventID()
	if err != nil {
		return Event{}, err
	}
	return Event{
		BridgeContractVersion: ContractVersion,
		EventType:             EventAlertCleared,
		EventID:               id,
		OccurredAt:            rfc3339(now),
		DeviceID:              devID,
		DeviceTypeKey:         typeKey,
		AccountPollSeq:        e.pollSeq,
		AlertCode:             code,
		AlertName:             tr.name,
		Known:                 tr.known,
		SuggestedAction:       suggestedActionForEvent(tr.name, tr.known),
		ClearedAt:             rfc3339(now),
		LastSeenAt:            rfc3339(tr.lastSeen),
	}, nil
}