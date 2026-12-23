package service

import (
	"context"
	"errors"
	"log/slog"
	"sort"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/client"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// ChunkFetcher reads a chunk from the first replica that returns valid data, marking bad copies
// as it goes (FR-S28, FR-S36, FR-S37).
type ChunkFetcher struct {
	store   *repository.Store
	workers *client.WorkerClient
	codec   *ChunkCodec
}

func NewChunkFetcher(store *repository.Store, workers *client.WorkerClient, codec *ChunkCodec) *ChunkFetcher {
	return &ChunkFetcher{store: store, workers: workers, codec: codec}
}

// Fetch returns the original bytes of the chunk, or 503 if no replica has a valid copy.
func (f *ChunkFetcher) Fetch(ctx context.Context, chunk model.Chunk, locations []model.ReplicaLocation) ([]byte, error) {
	_, original, err := f.fetch(ctx, chunk, locations)
	return original, err
}

// FetchStored returns the bytes as stored on disk (for copying during repair).
func (f *ChunkFetcher) FetchStored(ctx context.Context, chunk model.Chunk, locations []model.ReplicaLocation) ([]byte, error) {
	stored, _, err := f.fetch(ctx, chunk, locations)
	return stored, err
}

func (f *ChunkFetcher) fetch(ctx context.Context, chunk model.Chunk, locations []model.ReplicaLocation) ([]byte, []byte, error) {
	for _, location := range readOrder(chunk, locations) {
		stored, err := f.workers.Get(ctx, location.Address, chunk.ID)
		if err != nil {
			var callErr *client.CallError
			if errors.As(err, &callErr) && callErr.NotFound() {
				_ = f.store.Replicas.Delete(ctx, chunk.ID, location.WorkerID)
			}
			slog.Warn("replica read failed, trying next", "chunk", chunk.ID, "worker", location.WorkerID, "error", err)
			continue
		}
		original, err := f.codec.Restore(chunk, stored)
		if err != nil {
			slog.Warn("corrupt replica detected", "chunk", chunk.ID, "worker", location.WorkerID, "error", err)
			_ = f.store.Replicas.UpdateStatus(ctx, chunk.ID, location.WorkerID, model.ReplicaCorrupt)
			continue
		}
		return stored, original, nil
	}
	return nil, nil, apperror.Unavailable("no valid replica available for chunk " + chunk.ID)
}

// readOrder: OK copies at the current version, ALIVE workers first, then least-loaded.
// Copies on DEAD workers are tried last because the worker may have just come back.
func readOrder(chunk model.Chunk, locations []model.ReplicaLocation) []model.ReplicaLocation {
	var ordered []model.ReplicaLocation
	for _, location := range locations {
		if location.Status == model.ReplicaOK && location.Version == chunk.Version {
			ordered = append(ordered, location)
		}
	}
	sort.SliceStable(ordered, func(i, j int) bool {
		aliveI, aliveJ := ordered[i].WorkerStatus == model.WorkerAlive, ordered[j].WorkerStatus == model.WorkerAlive
		if aliveI != aliveJ {
			return aliveI
		}
		return ordered[i].WorkerUsedBytes < ordered[j].WorkerUsedBytes
	})
	return ordered
}
