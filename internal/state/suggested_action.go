package state

import "starlink-bridge/internal/resolver"

func suggestedActionForEvent(alertName string, known bool) string {
	if !known {
		return ""
	}
	return resolver.SuggestedActionForName(alertName)
}