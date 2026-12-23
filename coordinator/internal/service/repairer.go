package service

import (
	"context"
	"log/slog"
	"slices"
	"sort"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/client"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

const repairBatch = 200

// Repairer restores the replication factor and trims surplus or bad copies
// (FR-S20 to FR-S22, FR-S26, FR-S38).
type Repairer struct {
	store   *repository.Store
	workers *client.WorkerClient
	fetcher *ChunkFetcher
	writer  *ReplicaWriter
	rf      int
}

func NewRepairer(store *repository.Store, workers *client.WorkerClient, fetcher *ChunkFetcher,
	writer *ReplicaWriter, rf int) *Repairer {
	return &Repairer{store: store, workers: workers, fetcher: fetcher, writer: writer, rf: rf}
}

// Run does one repair pass followed by one trim pass.
func (r *Repairer) Run(ctx context.Context) error {
	under, err := r.store.Health.FindUnderReplicated(ctx, r.rf, repairBatch)
	if err != nil {
		return err
	}
	for _, chunkID := range under {
		r.repair(ctx, chunkID)
	}
	surplus, err := r.store.Health.FindNeedingTrim(ctx, r.rf, repairBatch)
	if err != nil {
		return err
	}
	for _, chunkID := range surplus {
		r.trim(ctx, chunkID)
	}
	return nil
}

// repair copies a valid replica to more workers, overwriting bad copies on ALIVE workers first.
func (r *Repairer) repair(ctx context.Context, chunkID string) {
	chunk, locations, err := r.load(ctx, chunkID)
	if err != nil || chunk == nil {
		return
	}
	usable, bad := splitByHealth(*chunk, locations)
	if len(usable) == 0 {
		slog.Error("chunk has no valid replica left", "chunk", chunkID)
		return
	}
	stored, err := r.fetcher.FetchStored(ctx, *chunk, usable)
	if err != nil {
		return
	}
	payload := model.ChunkPayload{ChunkID: chunk.ID, Version: chunk.Version, StoredBytes: stored,
		StoredChecksum: chunk.StoredChecksum}
	needed := r.rf - len(usable)
	for _, location := range bad {
		if needed > 0 && location.WorkerStatus == model.WorkerAlive {
			worker := model.Worker{ID: location.WorkerID, Address: location.Address}
			if ok, _ := r.writer.WriteTo(ctx, worker, payload); ok {
				needed--
			}
		}
	}
	if needed > 0 {
		excluded := make([]string, 0, len(locations))
		for _, location := range locations {
			excluded = append(excluded, location.WorkerID)
		}
		written, _ := r.writer.Write(ctx, payload, needed, excluded)
		needed -= len(written)
	}
	if needed > 0 {
		slog.Warn("chunk still under-replicated: not enough ALIVE workers", "chunk", chunkID, "missing", needed)
	} else {
		slog.Info("chunk re-replicated", "chunk", chunkID)
	}
}

// trim removes copies beyond rf (from the most-loaded workers) and bad copies on ALIVE workers
// once enough usable copies exist.
func (r *Repairer) trim(ctx context.Context, chunkID string) {
	chunk, locations, err := r.load(ctx, chunkID)
	if err != nil || chunk == nil {
		return
	}
	usable, bad := splitByHealth(*chunk, locations)
	if len(usable) < r.rf {
		return
	}
	sort.SliceStable(usable, func(i, j int) bool { return usable[i].WorkerUsedBytes > usable[j].WorkerUsedBytes })
	remove := slices.Concat(usable[:len(usable)-r.rf], bad)
	for _, location := range remove {
		if location.WorkerStatus != model.WorkerAlive {
			continue
		}
		if r.workers.DeleteQuietly(ctx, location.Address, chunk.ID) {
			_ = r.store.Replicas.Delete(ctx, chunk.ID, location.WorkerID)
			_ = r.store.Workers.AddUsedBytes(ctx, location.WorkerID, -int64(chunk.StoredSize))
			slog.Info("removed surplus replica", "chunk", chunk.ID, "worker", location.WorkerID)
		}
	}
}

func (r *Repairer) load(ctx context.Context, chunkID string) (*model.Chunk, []model.ReplicaLocation, error) {
	chunk, err := r.store.Chunks.Find(ctx, chunkID)
	if err != nil || chunk == nil {
		return nil, nil, err
	}
	locations, err := r.store.Replicas.LocationsForChunk(ctx, chunkID)
	return chunk, locations, err
}

// splitByHealth separates usable copies from corrupt/stale/outdated ones.
// Copies that are OK but on DEAD workers are in neither list: they may come back.
func splitByHealth(chunk model.Chunk, locations []model.ReplicaLocation) (usable, bad []model.ReplicaLocation) {
	for _, location := range locations {
		switch {
		case location.IsUsable(chunk.Version):
			usable = append(usable, location)
		case location.Status != model.ReplicaOK || location.Version != chunk.Version:
			bad = append(bad, location)
		}
	}
	return usable, bad
}
