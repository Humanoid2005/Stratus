// Package service holds the worker's business logic.
package service

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/humanoid/mini-cloud-store/worker-node/internal/apperror"
	"github.com/humanoid/mini-cloud-store/worker-node/internal/model"
	"github.com/humanoid/mini-cloud-store/worker-node/internal/repository"
)

const freeSpaceMargin = 16 << 20

var chunkIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)

// ChunkService stores, returns, deletes and verifies chunks (FR-S32 to FR-S34).
type ChunkService struct {
	repo          *repository.ChunkFileRepository
	capacityLimit int64
	used          atomic.Int64
	writeMu       sync.Mutex // serialises writes/deletes so usage stays accurate
}

// NewChunkService cleans up interrupted writes and computes current usage.
func NewChunkService(repo *repository.ChunkFileRepository, capacityLimit int64) (*ChunkService, error) {
	if err := repo.DeleteTempFiles(); err != nil {
		return nil, err
	}
	ids, err := repo.ListIDs()
	if err != nil {
		return nil, err
	}
	s := &ChunkService{repo: repo, capacityLimit: capacityLimit}
	for _, id := range ids {
		s.used.Add(repo.SizeOf(id))
	}
	return s, nil
}

// Store verifies the body against its checksum, rejects older versions and writes atomically.
func (s *ChunkService) Store(id string, data []byte, version int64, storedChecksum string) error {
	if err := validateID(id); err != nil {
		return err
	}
	if !strings.EqualFold(sha256Hex(data), storedChecksum) {
		return apperror.BadRequest("chunk body does not match X-Stored-Checksum")
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	if current, ok := s.repo.ReadMeta(id); ok && version < current.Version {
		return apperror.Conflict("worker holds a newer version of this chunk")
	}
	if err := s.ensureSpace(int64(len(data))); err != nil {
		return err
	}
	previous := s.repo.SizeOf(id)
	meta := model.ChunkMeta{Version: version, StoredChecksum: strings.ToLower(storedChecksum)}
	if err := s.repo.Write(id, data, meta); err != nil {
		return err
	}
	s.used.Add(int64(len(data)) - previous)
	return nil
}

// Read returns a chunk's bytes and version.
func (s *ChunkService) Read(id string) (model.StoredChunk, error) {
	if err := validateID(id); err != nil {
		return model.StoredChunk{}, err
	}
	data, ok, err := s.repo.ReadData(id)
	if err != nil {
		return model.StoredChunk{}, err
	}
	if !ok {
		return model.StoredChunk{}, apperror.NotFound("chunk not found: " + id)
	}
	meta, _ := s.repo.ReadMeta(id)
	return model.StoredChunk{Data: data, Version: meta.Version}, nil
}

// Delete is idempotent: deleting a missing chunk succeeds (FR-S29).
func (s *ChunkService) Delete(id string) error {
	if err := validateID(id); err != nil {
		return err
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	size := s.repo.SizeOf(id)
	if err := s.repo.Delete(id); err != nil {
		return err
	}
	s.used.Add(-size)
	return nil
}

// Verify re-hashes the file and compares it with expected, or with the sidecar checksum if empty.
func (s *ChunkService) Verify(id, expected string) (model.VerifyResult, error) {
	if err := validateID(id); err != nil {
		return model.VerifyResult{}, err
	}
	data, ok, err := s.repo.ReadData(id)
	if err != nil || !ok {
		return model.VerifyResult{ChunkID: id}, err
	}
	if expected == "" {
		meta, _ := s.repo.ReadMeta(id)
		expected = meta.StoredChecksum
	}
	return model.VerifyResult{ChunkID: id, Exists: true, Valid: strings.EqualFold(sha256Hex(data), expected)}, nil
}

// Inventory lists held chunks; a chunk without a readable sidecar reports version 0 (seen as stale).
func (s *ChunkService) Inventory() ([]model.ChunkSummary, error) {
	ids, err := s.repo.ListIDs()
	if err != nil {
		return nil, err
	}
	chunks := make([]model.ChunkSummary, 0, len(ids))
	for _, id := range ids {
		meta, _ := s.repo.ReadMeta(id)
		chunks = append(chunks, model.ChunkSummary{ChunkID: id, Version: meta.Version, Size: s.repo.SizeOf(id)})
	}
	return chunks, nil
}

// UsedBytes is the total size of stored chunks.
func (s *ChunkService) UsedBytes() int64 { return s.used.Load() }

// CapacityBytes is the configured limit, or the disk size when no limit is set.
func (s *ChunkService) CapacityBytes() int64 {
	if s.capacityLimit > 0 {
		return s.capacityLimit
	}
	total, _ := s.repo.DiskSpace()
	return total
}

func (s *ChunkService) ensureSpace(size int64) error {
	_, usable := s.repo.DiskSpace()
	overLimit := s.capacityLimit > 0 && s.used.Load()+size > s.capacityLimit
	if overLimit || usable < size+freeSpaceMargin {
		return apperror.InsufficientStorage("worker is out of space")
	}
	return nil
}

func validateID(id string) error {
	if !chunkIDPattern.MatchString(id) {
		return apperror.BadRequest("invalid chunk id")
	}
	return nil
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
