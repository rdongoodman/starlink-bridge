package resolver

import (
	"starlink-bridge/internal/poller"
)

// Resolver maps ActiveAlert codes using per-response metadata (contracts §2).
type Resolver struct {
	prior map[string]map[int]string // device_id -> alert_code -> last alert_name
}

// NewResolver constructs an empty resolver.
func NewResolver() *Resolver {
	return &Resolver{prior: make(map[string]map[int]string)}
}

// ResolveBatch resolves all rows in a parsed telemetry batch.
func (r *Resolver) ResolveBatch(batch poller.ParsedBatch) Result {
	out := Result{}
	for _, row := range batch.Rows {
		part := r.ResolveRow(row)
		out.Alerts = append(out.Alerts, part.Alerts...)
		out.Remaps = append(out.Remaps, part.Remaps...)
	}
	return out
}

// ResolveRow resolves active alert codes for one device row.
func (r *Resolver) ResolveRow(row poller.ParsedRow) Result {
	table := alertsTableFromMetadata(row.Metadata, row.DeviceTypeKey)
	out := Result{}

	active := make(map[int]struct{}, len(row.ActiveAlertCodes))
	for _, code := range row.ActiveAlertCodes {
		active[code] = struct{}{}
		name, known := lookupAlertName(table, code)
		ra := ResolvedAlert{
			DeviceTypeKey:   row.DeviceTypeKey,
			DeviceID:        row.DeviceID,
			AlertCode:       code,
			AlertName:       name,
			Known:           known,
			SuggestedAction: SuggestedActionForName(name),
		}
		out.Alerts = append(out.Alerts, ra)

		if old, ok := r.priorName(row.DeviceID, code); ok && old != name {
			out.Remaps = append(out.Remaps, AlertRemap{
				DeviceTypeKey: row.DeviceTypeKey,
				DeviceID:      row.DeviceID,
				AlertCode:     code,
				OldName:       old,
				NewName:       name,
				Known:         known,
			})
		}
		r.setPrior(row.DeviceID, code, name)
	}
	r.prunePrior(row.DeviceID, active)
	return out
}

func (r *Resolver) prunePrior(deviceID string, active map[int]struct{}) {
	byDev, ok := r.prior[deviceID]
	if !ok {
		return
	}
	for code := range byDev {
		if _, still := active[code]; !still {
			delete(byDev, code)
		}
	}
}

func (r *Resolver) priorName(deviceID string, code int) (string, bool) {
	byDev, ok := r.prior[deviceID]
	if !ok {
		return "", false
	}
	name, ok := byDev[code]
	return name, ok
}

func (r *Resolver) setPrior(deviceID string, code int, name string) {
	if r.prior[deviceID] == nil {
		r.prior[deviceID] = make(map[int]string)
	}
	r.prior[deviceID][code] = name
}