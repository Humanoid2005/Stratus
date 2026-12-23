// Package config loads coordinator settings from environment variables.
package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the coordinator's settings.
type Config struct {
	Port              string
	DatabaseURL       string
	InternalToken     string
	ReplicationFactor int
	ChunkSize         int
	MaxActiveKeys     int
	HeartbeatTimeout  time.Duration
	PendingTimeout    time.Duration
	FailureCheckEvery time.Duration
	RepairEvery       time.Duration
	ScrubEvery        time.Duration
	CleanupEvery      time.Duration
	AdminUsername     string
	AdminPassword     string
	AdminAPIKey       string // optional: only created when set
	SessionTTL        time.Duration
}

// Load reads the configuration, falling back to defaults for local runs.
func Load() Config {
	return Config{
		Port:              env("PORT", "8081"),
		DatabaseURL:       env("DB_URL", "postgres://cloudstore:cloudstore@localhost:5432/cloudstore"),
		InternalToken:     env("INTERNAL_TOKEN", "change-me"),
		ReplicationFactor: 2,
		ChunkSize:         1 << 20,
		MaxActiveKeys:     10,
		HeartbeatTimeout:  millis("HEARTBEAT_TIMEOUT_MS", 10_000),
		PendingTimeout:    millis("PENDING_TIMEOUT_MS", 30*60*1000),
		FailureCheckEvery: millis("FAILURE_CHECK_MS", 3_000),
		RepairEvery:       millis("REPAIR_INTERVAL_MS", 10_000),
		ScrubEvery:        millis("SCRUB_INTERVAL_MS", 5_000),
		CleanupEvery:      millis("CLEANUP_INTERVAL_MS", 60_000),
		AdminUsername:     env("ADMIN_USERNAME", "admin"),
		AdminPassword:     env("ADMIN_PASSWORD", "admin-password"),
		AdminAPIKey:       os.Getenv("ADMIN_API_KEY"),
		SessionTTL:        millis("SESSION_TTL_MS", 24*60*60*1000),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func millis(key string, fallback int64) time.Duration {
	value, err := strconv.ParseInt(os.Getenv(key), 10, 64)
	if err != nil {
		value = fallback
	}
	return time.Duration(value) * time.Millisecond
}
