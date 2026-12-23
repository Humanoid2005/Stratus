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

// ReplicaWriter places chunk copies on distinct workers, recording each as PENDING and then OK.
// A failed worker (down, out of space) is skipped and another is tried (FR-S12, FR-S18, FR-S31).
type ReplicaWriter struct {
	store   *repository.Store
	workers *client.WorkerClient
}

func NewReplicaWriter(store *repository.Store, workers *client.WorkerClient) *ReplicaWriter {
	return &ReplicaWriter{store: store, workers: workers}
}

// Choose returns up to count ALIVE workers, least-loaded first, that are not excluded and have
// room (FR-S19). It may return fewer; callers decide what that means.
func (w *ReplicaWriter) Choose(ctx context.Context, size int64, excluded []string, count int) ([]model.Worker, error) {
	alive, err := w.store.Workers.FindAlive(ctx)
	if err != nil {
		return nil, err
	}
	candidates := make([]model.Worker, 0, len(alive))
	for _, worker := range alive {
		if !slices.Contains(excluded, worker.ID) && worker.HasRoomFor(size) {
			candidates = append(candidates, worker)
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].UsedBytes < candidates[j].UsedBytes })
	return candidates[:min(count, len(candidates))], nil
}

// Write stores up to count copies on workers not in excluded and returns the workers that now
// hold a verified copy, which may be fewer than count.
func (w *ReplicaWriter) Write(ctx context.Context, p model.ChunkPayload, count int, excluded []string) ([]string, error) {
	tried := slices.Clone(excluded)
	var written []string
	for len(written) < count {
		candidates, err := w.Choose(ctx, int64(len(p.StoredBytes)), tried, count-len(written))
		if err != nil {
			return written, err
		}
		if len(candidates) == 0 {
			break
		}
		for _, worker := range candidates {
			tried = append(tried, worker.ID)
			ok, err := w.WriteTo(ctx, worker, p)
			if err != nil {
				return written, err
			}
			if ok {
				written = append(written, worker.ID)
			}
		}
	}
	return written, nil
}

// WriteTo writes one copy. It returns false (and no error) if the worker failed.
func (w *ReplicaWriter) WriteTo(ctx context.Context, worker model.Worker, p model.ChunkPayload) (bool, error) {
	if err := w.store.Replicas.Upsert(ctx, p.ChunkID, worker.ID, p.Version, model.ReplicaPending); err != nil {
		return false, err
	}
	if err := w.workers.Put(ctx, worker.Address, p); err != nil {
		slog.Warn("could not write chunk", "chunk", p.ChunkID, "worker", worker.ID, "error", err)
		return false, w.store.Replicas.Delete(ctx, p.ChunkID, worker.ID)
	}
	if err := w.store.Replicas.UpdateStatus(ctx, p.ChunkID, worker.ID, model.ReplicaOK); err != nil {
		return false, err
	}
	return true, w.store.Workers.AddUsedBytes(ctx, worker.ID, int64(len(p.StoredBytes)))
}
