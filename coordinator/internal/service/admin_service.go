package service

import (
	"context"
	"fmt"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// AdminService provides cluster health, chunk placement and bucket usage views for admins.
// None of them include file names or contents (FR-A02, FR-A06 to FR-A08).
type AdminService struct {
	store *repository.Store
	rf    int
}

func NewAdminService(store *repository.Store, rf int) *AdminService {
	return &AdminService{store: store, rf: rf}
}

func (s *AdminService) Status(ctx context.Context) (model.SystemStatus, error) {
	status := model.SystemStatus{ReplicationFactor: s.rf}
	var err error
	if status.Workers, err = s.store.Workers.FindAll(ctx); err != nil {
		return status, err
	}
	if status.TotalChunks, err = s.store.Health.CountChunks(ctx); err != nil {
		return status, err
	}
	if status.UnderReplicatedChunks, err = s.store.Health.CountUnderReplicated(ctx, s.rf); err != nil {
		return status, err
	}
	if status.CorruptReplicas, err = s.store.Replicas.CountByStatus(ctx, model.ReplicaCorrupt); err != nil {
		return status, err
	}
	if status.StaleReplicas, err = s.store.Replicas.CountByStatus(ctx, model.ReplicaStale); err != nil {
		return status, err
	}
	if status.Objects, err = s.store.Objects.CountComplete(ctx); err != nil {
		return status, err
	}
	status.TotalBytes, err = s.store.Objects.TotalCompleteBytes(ctx)
	if status.Workers == nil {
		status.Workers = []model.Worker{}
	}
	return status, err
}

// BucketOverview lists every bucket's owner, usage, quota and file count, without contents (FR-A06).
func (s *AdminService) BucketOverview(ctx context.Context) ([]model.AdminBucket, error) {
	buckets, err := s.store.Admin.BucketOverview(ctx)
	if buckets == nil {
		buckets = []model.AdminBucket{}
	}
	return buckets, err
}

// ChunkMap shows where copies of up to limit chunks live and their state, problem chunks first.
// Objects appear only as a short ID prefix; names and buckets stay private (FR-A08).
func (s *AdminService) ChunkMap(ctx context.Context, limit int) ([]model.ChunkLocation, error) {
	if limit < 1 || limit > 1000 {
		return nil, apperror.BadRequest("limit must be 1-1000")
	}
	chunks, err := s.store.Admin.MapChunks(ctx, limit, s.rf)
	if err != nil || len(chunks) == 0 {
		return []model.ChunkLocation{}, err
	}
	ids := make([]string, len(chunks))
	for i, c := range chunks {
		ids[i] = c.ID
	}
	locations, err := s.store.Admin.LocationsForChunks(ctx, ids)
	if err != nil {
		return nil, err
	}
	byChunk := map[string][]model.ReplicaView{}
	for _, l := range locations {
		byChunk[l.ChunkID] = append(byChunk[l.ChunkID],
			model.ReplicaView{WorkerID: l.WorkerID, Status: l.Status, Version: l.Version, WorkerStatus: l.WorkerStatus})
	}
	result := make([]model.ChunkLocation, 0, len(chunks))
	for _, c := range chunks {
		replicas := byChunk[c.ID]
		if replicas == nil {
			replicas = []model.ReplicaView{}
		}
		result = append(result, model.ChunkLocation{ObjectRef: c.ObjectID[:min(8, len(c.ObjectID))], Idx: c.Idx,
			Size: c.Size, StoredSize: c.StoredSize, Codec: c.Codec, Version: c.Version, Replicas: replicas})
	}
	return result, nil
}

// Decommission forgets a worker that was taken out of the cluster on purpose (scaling down), so it
// stops showing as DEAD. Only allowed once it is DEAD and every chunk it held has rf healthy copies
// on other workers; otherwise 409 and nothing changes. A worker with the same ID that registers
// later simply joins again.
func (s *AdminService) Decommission(ctx context.Context, workerID string) error {
	return s.store.WithTx(ctx, func(tx *repository.Store) error {
		worker, err := tx.Workers.Find(ctx, workerID)
		if err != nil || worker == nil {
			return firstErr(err, apperror.NotFound("worker not found: "+workerID))
		}
		if worker.Status != model.WorkerDead {
			return apperror.Conflict(workerID + " is still ALIVE; stop it and wait until it is marked DEAD")
		}
		short, err := tx.Admin.CountOnlyCopies(ctx, workerID, s.rf)
		if err != nil {
			return err
		}
		if short > 0 {
			return apperror.Conflict(fmt.Sprintf("%d chunks on %s do not yet have %d healthy copies elsewhere; wait for repair",
				short, workerID, s.rf))
		}
		_, err = tx.Admin.RemoveDeadWorker(ctx, workerID)
		return err
	})
}
