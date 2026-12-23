package service

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// PermissionService grants and revokes bucket access (FR-U14). A bucket always keeps an OWNER.
type PermissionService struct {
	store *repository.Store
}

func NewPermissionService(store *repository.Store) *PermissionService {
	return &PermissionService{store: store}
}

func (s *PermissionService) Grant(ctx context.Context, bucket, userID, value string) error {
	permission, ok := model.ParsePermission(value)
	if !ok {
		return apperror.BadRequest("permission must be READ, WRITE or OWNER")
	}
	return s.store.WithTx(ctx, func(tx *repository.Store) error {
		if err := requireTargets(ctx, tx, bucket, userID); err != nil {
			return err
		}
		if permission != model.PermissionOwner {
			if err := requireNotLastOwner(ctx, tx, bucket, userID); err != nil {
				return err
			}
		}
		return tx.Permissions.Upsert(ctx, bucket, userID, permission)
	})
}

func (s *PermissionService) Revoke(ctx context.Context, bucket, userID string) error {
	return s.store.WithTx(ctx, func(tx *repository.Store) error {
		if err := requireTargets(ctx, tx, bucket, userID); err != nil {
			return err
		}
		if err := requireNotLastOwner(ctx, tx, bucket, userID); err != nil {
			return err
		}
		deleted, err := tx.Permissions.Delete(ctx, bucket, userID)
		if err == nil && deleted == 0 {
			err = apperror.NotFound("user has no permission on this bucket")
		}
		return err
	})
}

// requireTargets locks the bucket row so concurrent owner changes are serialised.
func requireTargets(ctx context.Context, tx *repository.Store, bucket, userID string) error {
	found, err := tx.Buckets.FindForUpdate(ctx, bucket)
	if err != nil || found == nil {
		return firstErr(err, apperror.NotFound("bucket not found: "+bucket))
	}
	user, err := tx.Users.FindByID(ctx, userID)
	if err != nil || user == nil {
		return firstErr(err, apperror.NotFound("user not found"))
	}
	return nil
}

func requireNotLastOwner(ctx context.Context, tx *repository.Store, bucket, userID string) error {
	current, err := tx.Permissions.Find(ctx, bucket, userID)
	if err != nil || current == nil || *current != model.PermissionOwner {
		return err
	}
	owners, err := tx.Permissions.CountOwners(ctx, bucket)
	if err == nil && owners <= 1 {
		err = apperror.Conflict("a bucket must keep at least one OWNER")
	}
	return err
}
