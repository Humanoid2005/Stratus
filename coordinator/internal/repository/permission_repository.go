package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

type PermissionRepository struct{ db DBTX }

func (r *PermissionRepository) Upsert(ctx context.Context, bucket, userID string, permission model.Permission) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO bucket_permissions (bucket, user_id, permission) VALUES ($1, $2, $3)
		ON CONFLICT (bucket, user_id) DO UPDATE SET permission = EXCLUDED.permission`, bucket, userID, permission)
	return err
}

// Find returns the user's permission on the bucket, or nil if they have none.
func (r *PermissionRepository) Find(ctx context.Context, bucket, userID string) (*model.Permission, error) {
	values, err := queryValues[model.Permission](ctx, r.db,
		`SELECT permission FROM bucket_permissions WHERE bucket = $1 AND user_id = $2`, bucket, userID)
	if err != nil || len(values) == 0 {
		return nil, err
	}
	return &values[0], nil
}

func (r *PermissionRepository) Delete(ctx context.Context, bucket, userID string) (int64, error) {
	return exec(ctx, r.db, `DELETE FROM bucket_permissions WHERE bucket = $1 AND user_id = $2`, bucket, userID)
}

// ListForBucket returns everyone with access to the bucket.
func (r *PermissionRepository) ListForBucket(ctx context.Context, bucket string) ([]model.ShareEntry, error) {
	return queryAll[model.ShareEntry](ctx, r.db, `
		SELECT p.user_id, u.username, u.email, p.permission, NULL::timestamptz AS created_at
		FROM bucket_permissions p JOIN users u ON u.id = p.user_id
		WHERE p.bucket = $1 ORDER BY u.username`, bucket)
}

func (r *PermissionRepository) CountOwners(ctx context.Context, bucket string) (int64, error) {
	return queryValue[int64](ctx, r.db,
		`SELECT COUNT(*) FROM bucket_permissions WHERE bucket = $1 AND permission = 'OWNER'`, bucket)
}
