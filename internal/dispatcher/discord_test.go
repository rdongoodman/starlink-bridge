package dispatcher

import (
	"encoding/json"
	"testing"

	"starlink-bridge/internal/state"
)

func TestDiscordPayloadOpened(t *testing.T) {
	t.Parallel()
	wantAction := "A software update reboot is pending; schedule or expect a brief reconnection."
	raw, err := discordPayload(state.Event{
		EventType:       state.EventAlertOpened,
		EventID:         "e1",
		DeviceID:        "dev",
		DeviceTypeKey:   "u",
		AlertName:       "software_update_reboot_pending",
		AlertCode:       82,
		Known:           true,
		SuggestedAction: wantAction,
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if body["username"] != discordUsername {
		t.Fatalf("username: %v", body["username"])
	}
	embeds := body["embeds"].([]any)
	fields := embeds[0].(map[string]any)["fields"].([]any)
	var found bool
	for _, f := range fields {
		m := f.(map[string]any)
		if m["name"] == "Suggested Action" && m["value"] == wantAction {
			found = true
		}
	}
	if !found {
		t.Fatal("missing Suggested Action embed field")
	}
}

func TestDiscordOmitsSuggestedActionWhenEmpty(t *testing.T) {
	t.Parallel()
	raw, err := discordPayload(state.Event{
		EventType: state.EventAlertOpened, EventID: "e2",
		DeviceID: "dev", AlertName: "unknown:1", AlertCode: 1, Known: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	fields := body["embeds"].([]any)[0].(map[string]any)["fields"].([]any)
	for _, f := range fields {
		if f.(map[string]any)["name"] == "Suggested Action" {
			t.Fatal("unexpected Suggested Action field")
		}
	}
}