package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"regexp"
	"strings"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

const personalSuffix = "-default"

var invalidBucketChars = regexp.MustCompile(`[^a-z0-9-]`)

// BucketService handles bucket creation, listing, details, deletion and quotas
// (FR-U09 to FR-U13, FR-A06).
type BucketService struct {
	store *repository.Store
}

func NewBucketService(store *repository.Store) *BucketService {
	return &BucketService{store: store}
}

// Create makes the caller the owner with OWNER permission (FR-U10).
func (s *BucketService) Create(ctx context.Context, name, ownerID string) (model.BucketResponse, error) {
	if err := util.RequireBucketName(name); err != nil {
		return model.BucketResponse{}, err
	}
	err := s.store.WithTx(ctx, func(tx *repository.Store) error {
		if err := tx.Buckets.Insert(ctx, name, ownerID); err != nil {
			if repository.IsUniqueViolation(err) {
				return apperror.Conflict("bucket already exists: " + name)
			}
			return err
		}
		return tx.Permissions.Upsert(ctx, name, ownerID, model.PermissionOwner)
	})
	if err != nil {
		return model.BucketResponse{}, err
	}
	return s.Details(ctx, name, ownerID)
}

// createPersonal creates <username>-default, adding a random suffix if taken (FR-U02).
func (s *BucketService) createPersonal(ctx context.Context, tx *repository.Store, userID, username string) (string, error) {
	base := invalidBucketChars.ReplaceAllString(strings.ToLower(username), "-")
	name := base + personalSuffix
	for {
		exists, err := tx.Buckets.Exists(ctx, name)
		if err != nil {
			return "", err
		}
		if !exists {
			break
		}
		suffix := make([]byte, 2)
		_, _ = rand.Read(suffix)
		name = base + personalSuffix + "-" + hex.EncodeToString(suffix)
	}
	if err := tx.Buckets.Insert(ctx, name, userID); err != nil {
		return "", err
	}
	return name, tx.Permissions.Upsert(ctx, name, userID, model.PermissionOwner)
}

func (s *BucketService) Get(ctx context.Context, name string) (*model.Bucket, error) {
	bucket, err := s.store.Buckets.Find(ctx, name)
	if err == nil && bucket == nil {
		err = apperror.NotFound("bucket not found: " + name)
	}
	return bucket, err
}

// Details returns usage, quota, object count and the caller's permission (FR-U12).
func (s *BucketService) Details(ctx context.Context, name, userID string) (model.BucketResponse, error) {
	bucket, err := s.Get(ctx, name)
	if err != nil {
		return model.BucketResponse{}, err
	}
	count, err := s.store.Buckets.CountCompleteObjects(ctx, name)
	if err != nil {
		return model.BucketResponse{}, err
	}
	permission, err := s.store.Permissions.Find(ctx, name, userID)
	return model.BucketResponse{Name: bucket.Name, OwnerID: bucket.OwnerID, CreatedAt: bucket.CreatedAt,
		QuotaBytes: bucket.QuotaBytes, UsedBytes: bucket.UsedBytes, Permission: permission, ObjectCount: &count}, err
}

// List returns the buckets the user has any permission on, admins included (FR-U11, FR-A02).
func (s *BucketService) List(ctx context.Context, userID string) ([]model.BucketResponse, error) {
	return s.store.Buckets.ListForUser(ctx, userID)
}

// Delete only removes empty buckets that are not someone's personal bucket (FR-U13).
func (s *BucketService) Delete(ctx context.Context, name string) error {
	if _, err := s.Get(ctx, name); err != nil {
		return err
	}
	if personal, err := s.store.Buckets.IsPersonalBucket(ctx, name); err != nil || personal {
		return firstErr(err, apperror.Conflict("a user's personal bucket cannot be deleted"))
	}
	if hasObjects, err := s.store.Buckets.HasAnyObjects(ctx, name); err != nil || hasObjects {
		return firstErr(err, apperror.Conflict("bucket is not empty"))
	}
	return s.store.Buckets.Delete(ctx, name)
}

// SetQuota: nil means unlimited; a quota below current usage only blocks new uploads.
func (s *BucketService) SetQuota(ctx context.Context, name string, quota *int64, userID string) (model.BucketResponse, error) {
	if _, err := s.Get(ctx, name); err != nil {
		return model.BucketResponse{}, err
	}
	if quota != nil && *quota < 0 {
		return model.BucketResponse{}, apperror.BadRequest("quota_bytes must be >= 0 or null")
	}
	if err := s.store.Buckets.SetQuota(ctx, name, quota); err != nil {
		return model.BucketResponse{}, err
	}
	return s.Details(ctx, name, userID)
}

// RemainingQuota is the number of bytes that can still be added to the bucket.
func (s *BucketService) RemainingQuota(ctx context.Context, name string) (int64, error) {
	bucket, err := s.Get(ctx, name)
	if err != nil {
		return 0, err
	}
	if bucket.QuotaBytes == nil {
		return int64(^uint64(0) >> 1), nil
	}
	return max(0, *bucket.QuotaBytes-bucket.UsedBytes), nil
}

func firstErr(err error, fallback error) error {
	if err != nil {
		return err
	}
	return fallback
}
