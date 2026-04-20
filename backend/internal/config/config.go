package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

const (
	defaultPort           = "8080"
	defaultCORSOrigin     = "http://localhost:4200"
	defaultStreamInterval = 2 * time.Second
	defaultOpenBrowser    = true
)

// Config contains application runtime configuration.
type Config struct {
	Port           string
	CORSOrigin     string
	StreamInterval time.Duration
	OpenBrowser    bool
}

// Load reads environment variables into Config.
func Load() (Config, error) {
	cfg := Config{
		Port:           envOrDefault("PORT", defaultPort),
		CORSOrigin:     envOrDefault("CORS_ORIGIN", defaultCORSOrigin),
		StreamInterval: defaultStreamInterval,
		OpenBrowser:    envBoolOrDefault("OPEN_BROWSER", defaultOpenBrowser),
	}

	if rawInterval := os.Getenv("STREAM_INTERVAL"); rawInterval != "" {
		interval, err := time.ParseDuration(rawInterval)
		if err != nil {
			return Config{}, fmt.Errorf("parse STREAM_INTERVAL: %w", err)
		}

		if interval <= 0 {
			return Config{}, fmt.Errorf("STREAM_INTERVAL must be > 0")
		}

		cfg.StreamInterval = interval
	}

	return cfg, nil
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}

func envBoolOrDefault(key string, fallback bool) bool {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}

	switch strings.ToLower(raw) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
