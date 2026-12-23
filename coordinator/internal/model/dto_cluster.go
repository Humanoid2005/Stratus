package model

import "time"

// ChunkReport is one chunk a worker reports holding.
type ChunkReport struct {
	ChunkID string `json:"chunk_id"`
	Version int64  `json:"version"`
	Size    int64  `json:"size"`
}

type RegisterWorkerRequest struct {
	WorkerID      string        `json:"worker_id"`
	Address       string        `json:"address"`
	CapacityBytes int64         `json:"capacity_bytes"`
	UsedBytes     int64         `json:"used_bytes"`
	Chunks        []ChunkReport `json:"chunks"`
}

type HeartbeatRequest struct {
	WorkerID      string `json:"worker_id"`
	CapacityBytes int64  `json:"capacity_bytes"`
	UsedBytes     int64  `json:"used_bytes"`
}

// VerifyResult is a worker's answer to a scrubber verify call.
type VerifyResult struct {
	ChunkID string `json:"chunk_id"`
	Exists  bool   `json:"exists"`
	Valid   bool   `json:"valid"`
}

// SystemStatus is the admin view of cluster health (FR-A07).
type SystemStatus struct {
	Workers               []Worker `json:"workers"`
	ReplicationFactor     int      `json:"replication_factor"`
	TotalChunks           int64    `json:"total_chunks"`
	UnderReplicatedChunks int64    `json:"under_replicated_chunks"`
	CorruptReplicas       int64    `json:"corrupt_replicas"`
	StaleReplicas         int64    `json:"stale_replicas"`
	Objects               int64    `json:"objects"`
	TotalBytes            int64    `json:"total_bytes"`
}

// ChunkLocation is the admin view of one chunk and where its copies are (FR-A08).
type ChunkLocation struct {
	// ObjectRef is the first 8 characters of the object ID: enough to tell objects apart in the
	// chunk map without revealing names (FR-A08).
	ObjectRef  string        `json:"object_ref"`
	Idx        int           `json:"idx"`
	Size       int           `json:"size"`
	StoredSize int           `json:"stored_size"`
	Codec      string        `json:"codec"`
	Version    int64         `json:"version"`
	Replicas   []ReplicaView `json:"replicas"`
}

type ReplicaView struct {
	WorkerID     string        `json:"worker_id"`
	Status       ReplicaStatus `json:"status"`
	Version      int64         `json:"version"`
	WorkerStatus WorkerStatus  `json:"worker_status"`
}

// AdminBucket is one row of the admin's bucket overview: no file names or contents (FR-A06).
type AdminBucket struct {
	Name       string    `db:"name" json:"name"`
	Owner      *string   `db:"owner" json:"owner"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	QuotaBytes *int64    `db:"quota_bytes" json:"quota_bytes"`
	UsedBytes  int64     `db:"used_bytes" json:"used_bytes"`
	FileCount  int64     `db:"file_count" json:"file_count"`
}
