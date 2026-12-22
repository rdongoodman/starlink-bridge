package main

import (
	"errors"
	"os"
	"strconv"

	"starlink-bridge/internal/dispatcher"
	"starlink-bridge/internal/poller"
	"starlink-bridge/internal/state"
)

type config struct {
	OpsListen       string
	DLQPath         string
	PollBatchSize   int
	PollMaxLingerMs int
	Credentials     poller.TokenCredentials
	FlapState       state.Config
	Destinations    []dispatcher.Destination
}

func loadConfig() (config, error) {
	cfg := config{
		OpsListen:       "127.0.0.1:9090",
		PollBatchSize:   1000,
		PollMaxLingerMs: 15000,
		FlapState:       state.LoadConfig(),
		Credentials: poller.TokenCredentials{
			ClientID:     os.Getenv("STARLINK_CLIENT_ID"),
			ClientSecret: os.Getenv("STARLINK_CLIENT_SECRET"),
		},
	}
	if v := os.Getenv("BRIDGE_POLL_BATCH_SIZE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.PollBatchSize = n
		}
	}
	if v := os.Getenv("BRIDGE_POLL_MAX_LINGER_MS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.PollMaxLingerMs = n
		}
	}
	if v := os.Getenv("BRIDGE_OPS_LISTEN_ADDR"); v != "" {
		cfg.OpsListen = v
	}
	cfg.DLQPath = os.Getenv("BRIDGE_DLQ_PATH")

	if cfg.Credentials.ClientID == "" || cfg.Credentials.ClientSecret == "" {
		return cfg, errors.New("bridge: STARLINK_CLIENT_ID and STARLINK_CLIENT_SECRET required")
	}

	if u := dispatcher.GenericWebhookURL(); u != "" {
		cfg.Destinations = append(cfg.Destinations, dispatcher.Destination{
			ID:         "generic",
			Profile:    dispatcher.ProfileGeneric,
			URL:        u,
			HMACSecret: dispatcher.HMACSecret(),
		})
	}
	if u := dispatcher.DiscordURL(); u != "" {
		cfg.Destinations = append(cfg.Destinations, dispatcher.Destination{
			ID:      "discord",
			Profile: dispatcher.ProfileDiscord,
			URL:     u,
		})
	}
	return cfg, nil
}