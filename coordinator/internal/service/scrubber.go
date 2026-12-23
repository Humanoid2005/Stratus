package service

import (
	"context"
	"log/slog"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/client"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

const scrubBatch = 50

// Scrubber periodically asks workers to re-hash stored chunks so corruption is found even if
// nobody reads the data (FR-S39). It walks all replicas in order and wraps around.
type Scrubber struct {
	store       *repository.Store
	workers     *client.WorkerClient
	afterChunk  string
	afterWorker string
}

func NewScrubber(store *repository.Store, workers *client.WorkerClient) *Scrubber {
	return &Scrubber{store: store, workers: workers}
}

// Run checks the next batch of replicas.
func (s *Scrubber) Run(ctx context.Context) error {
	batch, err := s.store.Replicas.FindForScrub(ctx, s.afterChunk, s.afterWorker, scrubBatch)
	if err != nil {
		return err
	}
	if len(batch) == 0 {
		s.afterChunk, s.afterWorker = "", ""
		return nil
	}
	chunks, err := s.chunksOf(ctx, batch)
	if err != nil {
		return err
	}
	for _, location := range batch {
		s.afterChunk, s.afterWorker = location.ChunkID, location.WorkerID
		chunk, ok := chunks[location.ChunkID]
		if !ok {
			continue
		}
		s.check(ctx, chunk, location)
	}
	return nil
}

func (s *Scrubber) check(ctx context.Context, chunk model.Chunk, location model.ReplicaLocation) {
	result, err := s.workers.Verify(ctx, location.Address, chunk.ID, chunk.StoredChecksum)
	if err != nil {
		return // worker unreachable; the failure detector handles that
	}
	switch {
	case !result.Exists:
		slog.Warn("scrubber: replica missing", "chunk", chunk.ID, "worker", location.WorkerID)
		_ = s.store.Replicas.Delete(ctx, chunk.ID, location.WorkerID)
	case !result.Valid:
		slog.Warn("scrubber: corrupt replica", "chunk", chunk.ID, "worker", location.WorkerID)
		_ = s.store.Replicas.UpdateStatus(ctx, chunk.ID, location.WorkerID, model.ReplicaCorrupt)
	}
}

func (s *Scrubber) chunksOf(ctx context.Context, batch []model.ReplicaLocation) (map[string]model.Chunk, error) {
	ids := make([]string, len(batch))
	for i, location := range batch {
		ids[i] = location.ChunkID
	}
	found, err := s.store.Chunks.FindByIDs(ctx, ids)
	result := make(map[string]model.Chunk, len(found))
	for _, chunk := range found {
		result[chunk.ID] = chunk
	}
	return result, err
}
