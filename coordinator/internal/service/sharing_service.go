package service

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// SharingService shares buckets and individual files with other users, who are named by
// username or email (FR-U14, FR-U31 to FR-U34).
type SharingService struct {
	store       *repository.Store
	permissions *PermissionService
}

func NewSharingService(store *repository.Store, permissions *PermissionService) *SharingService {
	return &SharingService{store: store, permissions: permissions}
}

// BucketShares lists everyone with access to a bucket (the caller is checked as OWNER upstream).
func (s *SharingService) BucketShares(ctx context.Context, bucket string) ([]model.ShareEntry, error) {
	shares, err := s.store.Permissions.ListForBucket(ctx, bucket)
	return nonNil(shares), err
}

// ShareBucket grants READ, WRITE or OWNER on a bucket to the user with this username or email.
func (s *SharingService) ShareBucket(ctx context.Context, bucket string, req model.ShareRequest) error {
	user, err := s.resolveUser(ctx, req.User)
	if err != nil {
		return err
	}
	return s.permissions.Grant(ctx, bucket, user.ID, req.Permission)
}

// FileShares lists who a file is shared with. Only people who may share the file can see this.
func (s *SharingService) FileShares(ctx context.Context, actor model.Actor, objectID string) ([]model.ShareEntry, error) {
	if _, err := s.requireCanShare(ctx, actor, objectID); err != nil {
		return nil, err
	}
	shares, err := s.store.FileShares.List(ctx, objectID)
	return nonNil(shares), err
}

// ShareFile gives one user READ (view, download) or WRITE (also edit tags and delete) on one file.
func (s *SharingService) ShareFile(ctx context.Context, actor model.Actor, objectID string, req model.ShareRequest) error {
	permission, ok := model.ParsePermission(req.Permission)
	if !ok || permission == model.PermissionOwner {
		return apperror.BadRequest("file permission must be READ or WRITE")
	}
	if _, err := s.requireCanShare(ctx, actor, objectID); err != nil {
		return err
	}
	user, err := s.resolveUser(ctx, req.User)
	if err != nil {
		return err
	}
	if user.ID == actor.UserID {
		return apperror.BadRequest("you cannot share a file with yourself")
	}
	return s.store.FileShares.Upsert(ctx, objectID, user.ID, permission, actor.UserID)
}

// UnshareFile removes one user's access to a file.
func (s *SharingService) UnshareFile(ctx context.Context, actor model.Actor, objectID, userID string) error {
	if _, err := s.requireCanShare(ctx, actor, objectID); err != nil {
		return err
	}
	deleted, err := s.store.FileShares.Delete(ctx, objectID, userID)
	if err == nil && deleted == 0 {
		err = apperror.NotFound("this file is not shared with that user")
	}
	return err
}

// requireCanShare: the bucket's owners and the person who uploaded the file may share it. Admins
// get no special rights over user data (FR-A02).
func (s *SharingService) requireCanShare(ctx context.Context, actor model.Actor, objectID string) (*model.StoredObject, error) {
	object, err := s.store.Objects.FindComplete(ctx, objectID)
	if err != nil || object == nil {
		return nil, firstErr(err, apperror.NotFound("object not found"))
	}
	if object.UploadedBy != nil && *object.UploadedBy == actor.UserID {
		return object, nil
	}
	permission, err := s.store.Permissions.Find(ctx, object.Bucket, actor.UserID)
	if err != nil {
		return nil, err
	}
	if permission == nil || *permission != model.PermissionOwner {
		return nil, apperror.Forbidden("only the uploader or a bucket owner can share this file")
	}
	return object, nil
}

func (s *SharingService) resolveUser(ctx context.Context, login string) (*model.User, error) {
	if login == "" {
		return nil, apperror.BadRequest("enter a username or email to share with")
	}
	user, err := s.store.Users.FindByLogin(ctx, login)
	if err == nil && user == nil {
		err = apperror.NotFound("no user with username or email '" + login + "'")
	}
	return user, err
}

func nonNil(shares []model.ShareEntry) []model.ShareEntry {
	if shares == nil {
		return []model.ShareEntry{}
	}
	return shares
}
