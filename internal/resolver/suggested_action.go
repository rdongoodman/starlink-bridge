package resolver

import (
	"strings"
	"unicode"
)

var suggestedActions = map[string]string{
	"thermal_throttle":                      "Check that the Starlink device is properly ventilated and away from external heat sources.",
	"thermal_shutdown":                      "Check that the Starlink device is properly ventilated and away from external heat sources; service resumes once cooled.",
	"power_supply_thermal_throttling":         "Check that the power supply is properly ventilated and away from external heat sources.",
	"actuator_motor_stuck":                  "Check for debris jamming the actuator. If clear, submit a ticket to Starlink Support.",
	"power_disconnect_detected":             "If persistent, check the power source and cable connections to the power supply and terminal.",
	"high_time_obstruction":                 "Check that the Starlink has an unobstructed view in all directions.",
	"disabled_data_usage_exceeded_quota":    "Opt in to additional data or update the plan to resume service.",
	"geo_fenced":                            "Move the Starlink router to a country where service is permitted.",
	"software_update_reboot_pending":        "A software update reboot is pending; schedule or expect a brief reconnection.",
}

// SuggestedActionForName returns official guidance for a known alert name, or "" if unknown.
func SuggestedActionForName(alertName string) string {
	if alertName == "" || strings.HasPrefix(alertName, "unknown:") {
		return ""
	}
	return suggestedActions[normalizeAlertNameKey(alertName)]
}

func normalizeAlertNameKey(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	prevUnderscore := false
	for _, r := range strings.ToLower(strings.TrimSpace(name)) {
		if unicode.IsSpace(r) {
			if !prevUnderscore && b.Len() > 0 {
				b.WriteByte('_')
				prevUnderscore = true
			}
			continue
		}
		if r == '_' {
			if !prevUnderscore && b.Len() > 0 {
				b.WriteByte('_')
				prevUnderscore = true
			}
			continue
		}
		b.WriteRune(r)
		prevUnderscore = false
	}
	return strings.Trim(b.String(), "_")
}