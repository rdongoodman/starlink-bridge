package resolver

import (
	"testing"

	"starlink-bridge/internal/poller"
)

func TestSuggestedActionKnown(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		want string
	}{
		{"THERMAL_THROTTLE", suggestedActions["thermal_throttle"]},
		{"thermal shutdown", suggestedActions["thermal_shutdown"]},
		{"Power_Supply_Thermal_Throttling", suggestedActions["power_supply_thermal_throttling"]},
		{"software_update_reboot_pending", suggestedActions["software_update_reboot_pending"]},
	}
	for _, tc := range cases {
		if got := SuggestedActionForName(tc.name); got != tc.want {
			t.Fatalf("%q: got %q", tc.name, got)
		}
	}
}

func TestSuggestedActionUnknownOmits(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"unknown:999", "unknown:82", "NOT_IN_MAP", ""} {
		if got := SuggestedActionForName(name); got != "" {
			t.Fatalf("%q: want empty, got %q", name, got)
		}
	}
}

func TestResolveBatchSetsSuggestedAction(t *testing.T) {
	t.Parallel()
	r := NewResolver()
	res := r.ResolveRow(poller.ParsedRow{
		DeviceTypeKey: "u", DeviceID: "d1", ActiveAlertCodes: []int{82},
		Metadata: metaJSON(map[string]string{"82": "software_update_reboot_pending"}),
	})
	if res.Alerts[0].SuggestedAction == "" {
		t.Fatal("expected suggested_action on known alert")
	}
	res2 := r.ResolveRow(poller.ParsedRow{
		DeviceTypeKey: "u", DeviceID: "d2", ActiveAlertCodes: []int{999},
		Metadata: metaJSON(map[string]string{}),
	})
	if res2.Alerts[0].SuggestedAction != "" {
		t.Fatal("unknown code should omit suggested_action")
	}
}