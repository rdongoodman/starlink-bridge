package state

import (
	"os"
	"strconv"
	"time"
)

// Config holds flap and silence thresholds (contracts §3.4).
type Config struct {
	FlapOpenPolls  int
	FlapClearPolls int
	SilenceTimeout time.Duration
}

// DefaultConfig uses contract v1 defaults.
func DefaultConfig() Config {
	return Config{
		FlapOpenPolls:  2,
		FlapClearPolls: 2,
		SilenceTimeout: 120 * time.Second,
	}
}

// LoadConfig reads env overrides for bridge state tuning.
func LoadConfig() Config {
	cfg := DefaultConfig()
	if v := os.Getenv("BRIDGE_FLAP_OPEN_POLLS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.FlapOpenPolls = n
		}
	}
	if v := os.Getenv("BRIDGE_FLAP_CLEAR_POLLS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.FlapClearPolls = n
		}
	}
	if v := os.Getenv("BRIDGE_SILENCE_TIMEOUT_SEC"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.SilenceTimeout = time.Duration(n) * time.Second
		}
	}
	return cfg
}