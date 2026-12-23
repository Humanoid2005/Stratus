package service

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// FolderShares lists who a folder is shared with (bucket owners only) (FR-U39).
func (s *SharingService) FolderShares(ctx context.Context, actor model.Actor, bucket, path string) ([]model.ShareEntry, error) {
	path, err := s.requireCanShareFolder(ctx, actor, bucket, path)
	if err != nil {
		return nil, err
	}
	shares, err := s.store.FolderShares.List(ctx, bucket, path)
	return nonNil(shares), err
}

// ShareFolder gives one user READ or WRITE on everything in a folder, including sub-folders and
// files added later.
func (s *SharingService) ShareFolder(ctx context.Context, actor model.Actor, bucket, path string, req model.ShareRequest) error {
	permission, ok := model.ParsePermission(req.Permission)
	if !ok || permission == model.PermissionOwner {
		return apperror.BadRequest("folder permission must be READ or WRITE")
	}
	path, err := s.requireCanShareFolder(ctx, actor, bucket, path)
	if err != nil {
		return err
	}
	user, err := s.resolveUser(ctx, req.User)
	if err != nil {
		return err
	}
	if user.ID == actor.UserID {
		return apperror.BadRequest("you cannot share a folder with yourself")
	}
	return s.store.FolderShares.Upsert(ctx, bucket, path, user.ID, permission, actor.UserID)
}

// UnshareFolder removes one user's access to a folder.
func (s *SharingService) UnshareFolder(ctx context.Context, actor model.Actor, bucket, path, userID string) error {
	path, err := s.requireCanShareFolder(ctx, actor, bucket, path)
	if err != nil {
		return err
	}
	deleted, err := s.store.FolderShares.Delete(ctx, bucket, path, userID)
	if err == nil && deleted == 0 {
		err = apperror.NotFound("this folder is not shared with that user")
	}
	return err
}

// SharedFolders lists the folders shared with the user, for "Shared with me" (FR-U40).
func (s *SharingService) SharedFolders(ctx context.Context, userID string) ([]model.SharedFolder, error) {
	folders, err := s.store.FolderShares.ListSharedWith(ctx, userID)
	if folders == nil {
		folders = []model.SharedFolder{}
	}
	return folders, err
}

// requireCanShareFolder: a folder has no uploader, so only the bucket's owners may share it.
// It returns the normalised path.
func (s *SharingService) requireCanShareFolder(ctx context.Context, actor model.Actor, bucket, path string) (string, error) {
	path, err := util.FolderPath(path)
	if err != nil {
		return "", err
	}
	exists, err := s.store.Buckets.Exists(ctx, bucket)
	if err != nil || !exists {
		return "", firstErr(err, apperror.NotFound("bucket not found: "+bucket))
	}
	permission, err := s.store.Permissions.Find(ctx, bucket, actor.UserID)
	if err != nil {
		return "", err
	}
	if permission == nil || *permission != model.PermissionOwner {
		return "", apperror.Forbidden("only a bucket owner can share a folder")
	}
	return path, nil
}
