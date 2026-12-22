package poller

import "os"

const defaultTokenURL = "https://starlink.com/api/auth/connect/token"

// TokenURL returns the OAuth token endpoint (STARLINK_TOKEN_URL override).
func TokenURL() string {
	if v := os.Getenv("STARLINK_TOKEN_URL"); v != "" {
		return v
	}
	return defaultTokenURL
}