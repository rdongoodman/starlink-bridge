package dispatcher

import (
	"os"
	"strings"
)

const (
	headerTimestamp = "X-Webhook-Timestamp"
	headerEventID   = "X-Event-ID"
	headerSignature = "X-Signature-SHA256"
)

// DiscordURL selects webhook URL per contracts §5.1.
func DiscordURL() string {
	if strings.ToLower(os.Getenv("BRIDGE_ENV")) == "production" {
		if u := os.Getenv("BRIDGE_DISCORD_WEBHOOK_URL_PROD"); u != "" {
			return u
		}
	}
	return os.Getenv("BRIDGE_DISCORD_WEBHOOK_URL")
}

// GenericWebhookURL returns WEBHOOK_URL for HMAC destinations.
func GenericWebhookURL() string {
	return os.Getenv("WEBHOOK_URL")
}

// HMACSecret returns WEBHOOK_HMAC_SECRET.
func HMACSecret() string {
	return os.Getenv("WEBHOOK_HMAC_SECRET")
}