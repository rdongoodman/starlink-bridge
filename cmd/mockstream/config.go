package main

import (
	"os"
	"strings"
	"time"
)

// Env defaults documented in cmd/mockstream/README.md.
type config struct {
	ListenAddr        string
	Scenario          string
	RequireBearer     bool
	DisruptInterval   time.Duration
}

func loadConfig() config {
	cfg := config{
		ListenAddr:    "127.0.0.1:8080",
		Scenario:      "normal",
		RequireBearer: false,
	}
	if v := os.Getenv("MOCKSTREAM_LISTEN_ADDR"); v != "" {
		cfg.ListenAddr = v
	}
	if v := os.Getenv("MOCKSTREAM_SCENARIO"); v != "" {
		cfg.Scenario = strings.ToLower(strings.TrimSpace(v))
	}
	if v := os.Getenv("MOCKSTREAM_REQUIRE_BEARER"); v != "" {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes":
			cfg.RequireBearer = true
		}
	}
	return cfg
}