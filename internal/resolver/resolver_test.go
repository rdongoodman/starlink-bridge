package resolver

import (
	"encoding/json"
	"testing"

	"starlink-bridge/internal/poller"
)

func metaJSON(uAlerts map[string]string) json.RawMessage {
	raw, _ := json.Marshal(map[string]any{
		"enums": map[string]any{
			"AlertsByDeviceType": map[string]any{"u": uAlerts},
		},
	})
	return raw
}

func TestResolveKnownAndUnknown(t *testing.T) {
	t.Parallel()
	r := NewResolver()
	meta := metaJSON(map[string]string{"82": "software_update_reboot_pending"})
	row := poller.ParsedRow{
		DeviceTypeKey:    "u",
		DeviceID:         "dev-1",
		ActiveAlertCodes: []int{82, 999},
		Metadata:         meta,
	}
	res := r.ResolveRow(row)
	if len(res.Alerts) != 2 {
		t.Fatalf("alerts: %d", len(res.Alerts))
	}
	if !res.Alerts[0].Known || res.Alerts[0].AlertName != "software_update_reboot_pending" {
		t.Fatalf("known alert: %+v", res.Alerts[0])
	}
	if res.Alerts[0].SuggestedAction == "" {
		t.Fatal("expected suggested_action on known mapped alert")
	}
	if res.Alerts[1].Known || res.Alerts[1].AlertName != "unknown:999" {
		t.Fatalf("unknown alert: %+v", res.Alerts[1])
	}
	if res.Alerts[1].SuggestedAction != "" {
		t.Fatal("unknown alert should omit suggested_action")
	}
	if len(res.Remaps) != 0 {
		t.Fatalf("remaps: %+v", res.Remaps)
	}
}

func TestResolveMissingDeviceTypeKey(t *testing.T) {
	t.Parallel()
	r := NewResolver()
	meta := metaJSON(map[string]string{"82": "x"})
	row := poller.ParsedRow{
		DeviceTypeKey:    "r",
		DeviceID:         "dev-1",
		ActiveAlertCodes: []int{82},
		Metadata:         meta,
	}
	res := r.ResolveRow(row)
	if res.Alerts[0].Known || res.Alerts[0].AlertName != "unknown:82" {
		t.Fatalf("expected unknown: %+v", res.Alerts[0])
	}
}

func TestMidStreamEnumRemap(t *testing.T) {
	t.Parallel()
	r := NewResolver()
	row := poller.ParsedRow{
		DeviceTypeKey:    "u",
		DeviceID:         "dev-1",
		ActiveAlertCodes: []int{79},
		Metadata:         metaJSON(map[string]string{"79": "name_a"}),
	}
	r.ResolveRow(row)

	row.Metadata = metaJSON(map[string]string{"79": "name_b"})
	res := r.ResolveRow(row)
	if len(res.Remaps) != 1 {
		t.Fatalf("remaps: %+v", res.Remaps)
	}
	rm := res.Remaps[0]
	if rm.OldName != "name_a" || rm.NewName != "name_b" || rm.AlertCode != 79 {
		t.Fatalf("remap: %+v", rm)
	}
	if res.Alerts[0].AlertName != "name_b" {
		t.Fatalf("alert name: %+v", res.Alerts[0])
	}
}

func TestNoRemapWhenCodeAbsentBetweenPolls(t *testing.T) {
	t.Parallel()
	r := NewResolver()
	dev := "dev-1"
	r.ResolveRow(poller.ParsedRow{
		DeviceTypeKey: "u", DeviceID: dev, ActiveAlertCodes: []int{79},
		Metadata: metaJSON(map[string]string{"79": "name_a"}),
	})
	r.ResolveRow(poller.ParsedRow{
		DeviceTypeKey: "u", DeviceID: dev, ActiveAlertCodes: nil,
		Metadata: metaJSON(map[string]string{"79": "name_b"}),
	})
	res := r.ResolveRow(poller.ParsedRow{
		DeviceTypeKey: "u", DeviceID: dev, ActiveAlertCodes: []int{79},
		Metadata: metaJSON(map[string]string{"79": "name_b"}),
	})
	if len(res.Remaps) != 0 {
		t.Fatalf("expected no remap after gap: %+v", res.Remaps)
	}
}

func TestResolveBatchTable(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		codes  []int
		table  map[string]string
		wantN  int
		knownN int
	}{
		{"empty", nil, map[string]string{"82": "x"}, 0, 0},
		{"single", []int{82}, map[string]string{"82": "alert_x"}, 1, 1},
		{"all_unknown", []int{1, 2}, map[string]string{}, 2, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			local := NewResolver()
			res := local.ResolveRow(poller.ParsedRow{
				DeviceTypeKey: "u", DeviceID: "d",
				ActiveAlertCodes: tc.codes,
				Metadata:         metaJSON(tc.table),
			})
			if len(res.Alerts) != tc.wantN {
				t.Fatalf("alerts: %d", len(res.Alerts))
			}
			known := 0
			for _, a := range res.Alerts {
				if a.Known {
					known++
				}
			}
			if known != tc.knownN {
				t.Fatalf("known: %d", known)
			}
		})
	}
}