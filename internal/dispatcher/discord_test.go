package dispatcher

import (
	"encoding/json"
	"testing"

	"starlink-bridge/internal/state"
)

func TestDiscordPayloadOpened(t *testing.T) {
	t.Parallel()
	raw, err := discordPayload(state.Event{
		EventType:     state.EventAlertOpened,
		EventID:       "e1",
		DeviceID:      "dev",
		DeviceTypeKey: "u",
		AlertName:     "software_update_reboot_pending",
		AlertCode:     82,
		Known:         true,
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
}