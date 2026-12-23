package model

import "time"

// User is a row of users.
type User struct {
	ID             string    `db:"id" json:"user_id"`
	Username       string    `db:"username" json:"username"`
	PasswordHash   string    `db:"password_hash" json:"-"`
	Role           Role      `db:"role" json:"role"`
	PersonalBucket *string   `db:"personal_bucket" json:"personal_bucket"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	Email          *string   `db:"email" json:"email"`
	Phone          *string   `db:"phone" json:"phone"`
}

// Bucket is a row of buckets.
type Bucket struct {
	Name       string    `db:"name" json:"name"`
	OwnerID    *string   `db:"owner_id" json:"owner_id"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	QuotaBytes *int64    `db:"quota_bytes" json:"quota_bytes"`
	UsedBytes  int64     `db:"used_bytes" json:"used_bytes"`
}

// StoredObject is a row of objects.
type StoredObject struct {
	ID          string       `db:"id"`
	Bucket      string       `db:"bucket"`
	Name        string       `db:"name"`
	Size        int64        `db:"size"`
	ContentType string       `db:"content_type"`
	Checksum    *string      `db:"checksum"`
	NumChunks   int          `db:"num_chunks"`
	Status      ObjectStatus `db:"status"`
	UploadedBy  *string      `db:"uploaded_by"`
	CreatedAt   time.Time    `db:"created_at"`
	UpdatedAt   time.Time    `db:"updated_at"`
}

// Chunk is a row of chunks.
type Chunk struct {
	ID             string `db:"id"`
	ObjectID       string `db:"object_id"`
	Idx            int    `db:"idx"`
	Version        int64  `db:"version"`
	Size           int    `db:"size"`
	StoredSize     int    `db:"stored_size"`
	Codec          string `db:"codec"`
	Checksum       string `db:"checksum"`
	StoredChecksum string `db:"stored_checksum"`
}

// Worker is a row of workers.
type Worker struct {
	ID            string       `db:"id" json:"id"`
	Address       string       `db:"address" json:"address"`
	Status        WorkerStatus `db:"status" json:"status"`
	LastHeartbeat *time.Time   `db:"last_heartbeat" json:"last_heartbeat"`
	UsedBytes     int64        `db:"used_bytes" json:"used_bytes"`
	CapacityBytes *int64       `db:"capacity_bytes" json:"capacity_bytes"`
}

// HasRoomFor reports whether the worker can take another size bytes.
func (w Worker) HasRoomFor(size int64) bool {
	return w.CapacityBytes == nil || *w.CapacityBytes-w.UsedBytes >= size
}

// Replica is a row of replicas.
type Replica struct {
	ChunkID   string        `db:"chunk_id"`
	WorkerID  string        `db:"worker_id"`
	Version   int64         `db:"version"`
	Status    ReplicaStatus `db:"status"`
	UpdatedAt time.Time     `db:"updated_at"`
}

// ReplicaLocation is a replica joined with its worker.
type ReplicaLocation struct {
	ChunkID         string        `db:"chunk_id"`
	WorkerID        string        `db:"worker_id"`
	Address         string        `db:"address"`
	WorkerStatus    WorkerStatus  `db:"worker_status"`
	WorkerUsedBytes int64         `db:"worker_used_bytes"`
	Version         int64         `db:"version"`
	Status          ReplicaStatus `db:"status"`
}

// IsUsable: copy marked OK, at the chunk's current version, on an ALIVE worker.
func (l ReplicaLocation) IsUsable(chunkVersion int64) bool {
	return l.Status == ReplicaOK && l.Version == chunkVersion && l.WorkerStatus == WorkerAlive
}

// ChunkPayload is the bytes to send to workers for one chunk, as stored (possibly compressed).
type ChunkPayload struct {
	ChunkID        string
	Version        int64
	StoredBytes    []byte
	StoredChecksum string
}

// PreparedChunk is a chunk row ready to insert plus the bytes to store for it.
type PreparedChunk struct {
	Chunk       Chunk
	StoredBytes []byte
}

func (p PreparedChunk) Payload() ChunkPayload {
	return ChunkPayload{p.Chunk.ID, p.Chunk.Version, p.StoredBytes, p.Chunk.StoredChecksum}
}

// UploadCommand is what the Request Service sends along with an upload stream.
type UploadCommand struct {
	Bucket      string
	Name        string
	ContentType string
	UploadedBy  string
	Metadata    map[string]string
	// Replace overwrites an existing file with the same name instead of failing with 409 (FR-U43).
	Replace bool
}
