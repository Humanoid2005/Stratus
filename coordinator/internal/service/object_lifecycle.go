package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/client"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// ObjectLifecycle performs an object's status changes: PENDING → COMPLETE → DELETING → removed
// (FR-S11, FR-S14, FR-S15, FR-S17).
type ObjectLifecycle struct {
	store   *repository.Store
	workers *client.WorkerClient
}

func NewObjectLifecycle(store *repository.Store, workers *client.WorkerClient) *ObjectLifecycle {
	return &ObjectLifecycle{store: store, workers: workers}
}

// CreatePending inserts the PENDING row. Unless replacing, a taken name fails here, before any
// chunk is written.
func (l *ObjectLifecycle) CreatePending(ctx context.Context, cmd model.UploadCommand, contentType string) (string, error) {
	bucket, err := l.store.Buckets.Find(ctx, cmd.Bucket)
	if err != nil || bucket == nil {
		return "", firstErr(err, apperror.NotFound("bucket not found: "+cmd.Bucket))
	}
	if !cmd.Replace {
		existing, err := l.store.Objects.FindCompleteByName(ctx, cmd.Bucket, cmd.Name)
		if err != nil {
			return "", err
		}
		if existing != nil {
			return "", nameTaken(cmd.Name)
		}
	}
	id := uuid.NewString()
	return id, l.store.Objects.InsertPending(ctx, id, cmd, contentType)
}

// Complete makes the object visible, saves custom metadata and charges the bucket, all at once.
// When replacing, the old file with the same name is hidden in the same transaction and its shares
// and tags carry over (new tags win); the caller then purges the returned old ID.
func (l *ObjectLifecycle) Complete(ctx context.Context, id string, cmd model.UploadCommand, size int64,
	checksum string, numChunks int) (replaced string, err error) {
	err = l.store.WithTx(ctx, func(tx *repository.Store) error {
		bucket, err := tx.Buckets.FindForUpdate(ctx, cmd.Bucket)
		if err != nil || bucket == nil {
			return firstErr(err, apperror.NotFound("bucket not found"))
		}
		metadata := cmd.Metadata
		if cmd.Replace {
			old, err := tx.Objects.FindCompleteByName(ctx, cmd.Bucket, cmd.Name)
			if err != nil {
				return err
			}
			if old != nil {
				if metadata, err = l.takeOver(ctx, tx, old, id, cmd.Metadata); err != nil {
					return err
				}
				bucket.UsedBytes -= old.Size
				replaced = old.ID
			}
		}
		if bucket.QuotaBytes != nil && bucket.UsedBytes+size > *bucket.QuotaBytes {
			return apperror.Conflict("upload exceeds the bucket quota")
		}
		if err := tx.Objects.Complete(ctx, id, size, checksum, numChunks); err != nil {
			if repository.IsUniqueViolation(err) { // another upload with this name finished first
				return nameTaken(cmd.Name)
			}
			return err
		}
		if err := tx.Metadata.UpsertAll(ctx, id, metadata); err != nil {
			return err
		}
		return tx.Buckets.AddUsedBytes(ctx, cmd.Bucket, size)
	})
	return replaced, err
}

// takeOver copies the old file's shares to the new one, hides the old file and releases its quota.
// It returns the old tags merged with the new ones.
func (l *ObjectLifecycle) takeOver(ctx context.Context, tx *repository.Store, old *model.StoredObject, id string,
	tags map[string]string) (map[string]string, error) {
	merged, err := tx.Metadata.Find(ctx, old.ID)
	if err != nil {
		return nil, err
	}
	for key, value := range tags {
		merged[key] = value
	}
	if err := tx.FileShares.CopyAll(ctx, old.ID, id); err != nil {
		return nil, err
	}
	if err := tx.Objects.SetStatus(ctx, old.ID, model.ObjectDeleting); err != nil {
		return nil, err
	}
	return merged, tx.Buckets.AddUsedBytes(ctx, old.Bucket, -old.Size)
}

func nameTaken(name string) error {
	return apperror.Conflict("an object named '" + name + "' already exists in the bucket")
}

// MarkDeleting hides the object immediately and releases its quota (FR-S14 step 1).
func (l *ObjectLifecycle) MarkDeleting(ctx context.Context, id string) error {
	return l.store.WithTx(ctx, func(tx *repository.Store) error {
		object, err := tx.Objects.FindCompleteForUpdate(ctx, id)
		if err != nil || object == nil {
			return firstErr(err, apperror.NotFound("object not found"))
		}
		if err := tx.Objects.SetStatus(ctx, id, model.ObjectDeleting); err != nil {
			return err
		}
		return tx.Buckets.AddUsedBytes(ctx, object.Bucket, -object.Size)
	})
}

// Purge deletes every stored copy of the object's chunks, then its rows (chunks, replicas and
// metadata cascade). Copies on unreachable workers become orphans removed later (FR-S27).
func (l *ObjectLifecycle) Purge(ctx context.Context, id string) error {
	locations, err := l.store.Replicas.LocationsForObject(ctx, id)
	if err != nil {
		return err
	}
	for _, location := range locations {
		l.workers.DeleteQuietly(ctx, location.Address, location.ChunkID)
	}
	return l.store.Objects.Delete(ctx, id)
}

// Delete runs the full delete sequence for a client request (FR-U24, FR-S14).
func (l *ObjectLifecycle) Delete(ctx context.Context, id string) error {
	if err := l.MarkDeleting(ctx, id); err != nil {
		return err
	}
	return l.Purge(ctx, id)
}
