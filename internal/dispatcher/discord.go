package dispatcher

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"starlink-bridge/internal/state"
)

const discordUsername = "Starlink Bridge"

func discordPayload(ev state.Event) ([]byte, error) {
	embed := map[string]any{
		"title":  truncate(discordTitle(ev.EventType), 256),
		"color":  discordColor(ev.EventType),
		"fields": discordFields(ev),
	}
	body := map[string]any{
		"username":          discordUsername,
		"allowed_mentions":  map[string]any{"parse": []any{}},
		"embeds":            []any{embed},
	}
	return json.Marshal(body)
}

func discordTitle(eventType string) string {
	switch eventType {
	case state.EventAlertOpened:
		return "Starlink alert opened"
	case state.EventAlertCleared:
		return "Starlink alert cleared"
	case state.EventTerminalSilent:
		return "Starlink terminal silent"
	default:
		return "Starlink bridge event"
	}
}

func discordColor(eventType string) int {
	switch eventType {
	case state.EventAlertOpened:
		return 15158332
	case state.EventAlertCleared:
		return 3066993
	case state.EventTerminalSilent:
		return 16776960
	default:
		return 0
	}
}

func discordFields(ev state.Event) []map[string]string {
	if ev.EventType == state.EventTerminalSilent {
		alerts := "none"
		if len(ev.LastKnownAlertCodes) > 0 {
			parts := make([]string, len(ev.LastKnownAlertCodes))
			for i, c := range ev.LastKnownAlertCodes {
				parts[i] = strconv.Itoa(c)
			}
			alerts = strings.Join(parts, ",")
		}
		return []map[string]string{
			field("Device", ev.DeviceID),
			field("Silent since", ev.SilentSince),
			field("Last seen", ev.LastSeenAt),
			field("Last alerts", alerts),
		}
	}
	alert := fmt.Sprintf("%s (%d)", ev.AlertName, ev.AlertCode)
	fields := []map[string]string{
		field("Device", ev.DeviceID),
		field("Type", ev.DeviceTypeKey),
		field("Alert", alert),
		field("Known", strconv.FormatBool(ev.Known)),
		field("Event ID", ev.EventID),
	}
	if ev.SuggestedAction != "" {
		fields = append(fields, field("Suggested Action", ev.SuggestedAction))
	}
	return fields
}

func field(name, value string) map[string]string {
	return map[string]string{
		"name":  truncate(name, 256),
		"value": truncate(value, 1024),
	}
}

func truncate(s string, max int) string {
	if max <= 0 || len(s) <= max {
		return s
	}
	if max <= 1 {
		return s[:max]
	}
	return s[:max-1] + "…"
}