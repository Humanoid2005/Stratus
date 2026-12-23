// Package model holds the worker's data types.
package model

// ChunkMeta is the sidecar data kept next to each chunk file.
type ChunkMeta struct {
	Version        int64
	StoredChecksum string
}

// StoredChunk is chunk bytes read from disk with the version they were written as.
type StoredChunk struct {
	Data    []byte
	Version int64
}

// ChunkSummary is one entry of the worker's chunk inventory (block report).
type ChunkSummary struct {
	ChunkID string `json:"chunk_id"`
	Version int64  `json:"version"`
	Size    int64  `json:"size"`
}

// VerifyResult is the result of re-hashing a stored chunk for the scrubber.
type VerifyResult struct {
	ChunkID string `json:"chunk_id"`
	Exists  bool   `json:"exists"`
	Valid   bool   `json:"valid"`
}

// RegisterRequest is the body of POST /internal/workers/register.
type RegisterRequest struct {
	WorkerID      string         `json:"worker_id"`
	Address       string         `json:"address"`
	CapacityBytes int64          `json:"capacity_bytes"`
	UsedBytes     int64          `json:"used_bytes"`
	Chunks        []ChunkSummary `json:"chunks"`
}

// HeartbeatRequest is the body of POST /internal/workers/heartbeat.
type HeartbeatRequest struct {
	WorkerID      string `json:"worker_id"`
	CapacityBytes int64  `json:"capacity_bytes"`
	UsedBytes     int64  `json:"used_bytes"`
}
