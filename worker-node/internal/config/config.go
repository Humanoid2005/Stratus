// Package config loads worker settings from environment variables.
package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds the worker's settings.
type Config struct {
	Port              string
	WorkerID          string
	Address           string // URL the Coordinator uses to reach this worker
	DataDir           string
	CoordinatorURL    string
	InternalToken     string
	HeartbeatInterval time.Duration
	CapacityBytes     int64 // 0 means "use the disk's total space"
}

// Load reads the configuration, falling back to defaults for local runs.
func Load() Config {
	id := env("WORKER_ID", "worker1")
	port := env("PORT", "9000")
	return Config{
		Port:              port,
		WorkerID:          id,
		Address:           env("WORKER_ADDRESS", "http://localhost:"+port),
		DataDir:           env("WORKER_DATA_DIR", "./data"),
		CoordinatorURL:    env("COORDINATOR_URL", "http://localhost:8081"),
		InternalToken:     env("INTERNAL_TOKEN", "change-me"),
		HeartbeatInterval: time.Duration(envInt("HEARTBEAT_INTERVAL_MS", 3000)) * time.Millisecond,
		CapacityBytes:     envInt("WORKER_CAPACITY_BYTES", 0),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envInt(key string, fallback int64) int64 {
	value, err := strconv.ParseInt(os.Getenv(key), 10, 64)
	if err != nil {
		return fallback
	}
	return value
}
