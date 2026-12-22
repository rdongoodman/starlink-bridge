package poller

import "os"

const defaultTelemetryURL = "https://starlink.com/api/public/v2/telemetry/stream"

// TelemetryURL returns the telemetry stream endpoint (STARLINK_TELEMETRY_URL override).
func TelemetryURL() string {
	if v := os.Getenv("STARLINK_TELEMETRY_URL"); v != "" {
		return v
	}
	return defaultTelemetryURL
}