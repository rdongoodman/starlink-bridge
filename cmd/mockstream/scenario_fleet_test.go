package main

import (
	"testing"
)

func TestScenarioFleetBatch(t *testing.T) {
	t.Parallel()
	srv, err := newServer(config{Scenario: "fleet"})
	if err != nil {
		t.Fatal(err)
	}
	h := srv.routes()

	out0 := postBatch(t, h, `{"maxLingerMs":0}`, "")
	values0 := out0["data"].(map[string]any)["values"].([]any)
	if len(values0) != fleetTotal {
		t.Fatalf("poll0 rows: got %d want %d", len(values0), fleetTotal)
	}

	out1 := postBatch(t, h, `{"maxLingerMs":0}`, "")
	values1 := out1["data"].(map[string]any)["values"].([]any)
	if len(values1) != fleetTotal {
		t.Fatalf("poll1 rows: got %d want %d", len(values1), fleetTotal)
	}

	out2 := postBatch(t, h, `{"maxLingerMs":0}`, "")
	values2 := out2["data"].(map[string]any)["values"].([]any)
	wantAfterDrop := fleetTotal - (fleetSilentEnd - fleetSilentStart + 1)
	if len(values2) != wantAfterDrop {
		t.Fatalf("poll2 rows: got %d want %d", len(values2), wantAfterDrop)
	}

	var healthy, alertKnown, alertUnknown int
	for _, v := range values0 {
		row := v.([]any)
		alerts := row[3].([]any)
		switch {
		case len(alerts) == 0:
			healthy++
		case codeInt(alerts[0]) == 82:
			alertKnown++
		case codeInt(alerts[0]) == 999:
			alertUnknown++
		}
	}
	silentCount := fleetSilentEnd - fleetSilentStart + 1
	if healthy != fleetHealthyEnd+silentCount {
		t.Fatalf("healthy: %d want %d", healthy, fleetHealthyEnd+silentCount)
	}
	wantKnown := fleetAlertEnd - fleetAlertStart - 1
	if alertKnown != wantKnown {
		t.Fatalf("known alerts: %d want %d", alertKnown, wantKnown)
	}
	if alertUnknown != 2 {
		t.Fatalf("unknown alerts: %d", alertUnknown)
	}
}

func codeInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case float64:
		return int(n)
	default:
		return 0
	}
}