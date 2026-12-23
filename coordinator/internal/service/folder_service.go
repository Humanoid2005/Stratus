package service

import (
	"context"
	"strings"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// FolderService renames and moves files and folders, and deletes folders (FR-U36 to FR-U38).
// Only names and buckets change; chunks stay where they are because chunk IDs use the object ID.
// Permission checks happen in the Request Service before these run.
type FolderService struct {
	store     *repository.Store
	lifecycle *ObjectLifecycle
}

func NewFolderService(store *repository.Store, lifecycle *ObjectLifecycle) *FolderService {
	return &FolderService{store: store, lifecycle: lifecycle}
}

// MoveObject renames a file and/or moves it to another bucket, keeping its ID, shares and chunks.
func (s *FolderService) MoveObject(ctx context.Context, id string, req model.MoveObjectRequest) error {
	return s.store.WithTx(ctx, func(tx *repository.Store) error {
		object, err := tx.Objects.FindCompleteForUpdate(ctx, id)
		if err != nil || object == nil {
			return firstErr(err, apperror.NotFound("object not found"))
		}
		bucket, name := orDefault(req.Bucket, object.Bucket), orDefault(strings.TrimLeft(req.Name, "/"), object.Name)
		if err := util.RequireObjectName(name); err != nil {
			return err
		}
		if strings.HasSuffix(object.Name, "/") != strings.HasSuffix(name, "/") {
			return apperror.BadRequest("a file name cannot end in '/'; use the folder endpoints for folders")
		}
		if bucket == object.Bucket && name == object.Name {
			return nil
		}
		if err := moveBytes(ctx, tx, object.Bucket, bucket, object.Size); err != nil {
			return err
		}
		return conflictIfTaken(tx.Folders.MoveObject(ctx, id, bucket, name), "an object named '"+name+"' already exists")
	})
}

// MoveFolder renames or moves every object under the folder, and the folder's shares with it.
func (s *FolderService) MoveFolder(ctx context.Context, req model.MoveFolderRequest) (model.FolderResult, error) {
	from, err := util.FolderPath(req.Path)
	if err != nil {
		return model.FolderResult{}, err
	}
	to, err := util.FolderPath(req.TargetPath)
	if err != nil {
		return model.FolderResult{}, err
	}
	target := orDefault(req.TargetBucket, req.Bucket)
	if target == req.Bucket && strings.HasPrefix(to, from) {
		return model.FolderResult{}, apperror.BadRequest("a folder cannot be moved into itself")
	}
	result := model.FolderResult{Bucket: target, Path: to}
	err = s.store.WithTx(ctx, func(tx *repository.Store) error {
		objects, err := tx.Folders.ListUnder(ctx, req.Bucket, from)
		if err != nil {
			return err
		}
		if len(objects) == 0 {
			return apperror.NotFound("folder not found: " + req.Bucket + "/" + from)
		}
		var size int64
		for _, object := range objects {
			size += object.Size
		}
		if err := moveBytes(ctx, tx, req.Bucket, target, size); err != nil {
			return err
		}
		result.Objects, err = tx.Folders.MoveUnder(ctx, req.Bucket, from, target, to)
		if err = conflictIfTaken(err, "the target already has a file with the same name as one being moved"); err != nil {
			return err
		}
		return conflictIfTaken(tx.FolderShares.MoveUnder(ctx, req.Bucket, from, target, to),
			"the target folder is already shared with someone this folder is shared with")
	})
	return result, err
}

// DeleteFolder deletes every object under the folder (and their chunks) and the folder's shares.
func (s *FolderService) DeleteFolder(ctx context.Context, bucket, path string) (model.FolderResult, error) {
	path, err := util.FolderPath(path)
	if err != nil {
		return model.FolderResult{}, err
	}
	objects, err := s.store.Folders.ListUnder(ctx, bucket, path)
	if err != nil {
		return model.FolderResult{}, err
	}
	if len(objects) == 0 {
		return model.FolderResult{}, apperror.NotFound("folder not found: " + bucket + "/" + path)
	}
	result := model.FolderResult{Bucket: bucket, Path: path}
	for _, object := range objects {
		if err := s.lifecycle.Delete(ctx, object.ID); err != nil {
			return result, err
		}
		result.Objects++
	}
	return result, s.store.FolderShares.DeleteUnder(ctx, bucket, path)
}

// moveBytes moves size bytes of usage between buckets, checking the target's quota (FR-U20).
func moveBytes(ctx context.Context, tx *repository.Store, from, to string, size int64) error {
	if from == to {
		return nil
	}
	bucket, err := tx.Buckets.FindForUpdate(ctx, to)
	if err != nil || bucket == nil {
		return firstErr(err, apperror.NotFound("bucket not found: "+to))
	}
	if bucket.QuotaBytes != nil && bucket.UsedBytes+size > *bucket.QuotaBytes {
		return apperror.Conflict("the move would exceed the quota of bucket " + to)
	}
	if err := tx.Buckets.AddUsedBytes(ctx, from, -size); err != nil {
		return err
	}
	return tx.Buckets.AddUsedBytes(ctx, to, size)
}

func conflictIfTaken(err error, message string) error {
	if repository.IsUniqueViolation(err) {
		return apperror.Conflict(message)
	}
	return err
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
