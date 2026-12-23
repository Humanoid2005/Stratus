package repository

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
)

// ObjectPermissionRepository stores per-file shares (object_permissions).
type ObjectPermissionRepository struct{ db DBTX }

func (r *ObjectPermissionRepository) Upsert(ctx context.Context, objectID, userID string, permission model.Permission,
	grantedBy string) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO object_permissions (object_id, user_id, permission, granted_by) VALUES ($1, $2, $3, NULLIF($4, ''))
		ON CONFLICT (object_id, user_id) DO UPDATE SET permission = EXCLUDED.permission, granted_by = EXCLUDED.granted_by`,
		objectID, userID, permission, grantedBy)
	return err
}

// Find returns the user's permission on the object, or nil if it is not shared with them.
func (r *ObjectPermissionRepository) Find(ctx context.Context, objectID, userID string) (*model.Permission, error) {
	values, err := queryValues[model.Permission](ctx, r.db,
		`SELECT permission FROM object_permissions WHERE object_id = $1 AND user_id = $2`, objectID, userID)
	if err != nil || len(values) == 0 {
		return nil, err
	}
	return &values[0], nil
}

// CopyAll gives the object `to` the same shares as `from` (used when a file is replaced).
func (r *ObjectPermissionRepository) CopyAll(ctx context.Context, from, to string) error {
	_, err := exec(ctx, r.db, `
		INSERT INTO object_permissions (object_id, user_id, permission, granted_by, created_at)
		SELECT $2, user_id, permission, granted_by, created_at FROM object_permissions WHERE object_id = $1
		ON CONFLICT DO NOTHING`, from, to)
	return err
}

func (r *ObjectPermissionRepository) Delete(ctx context.Context, objectID, userID string) (int64, error) {
	return exec(ctx, r.db, `DELETE FROM object_permissions WHERE object_id = $1 AND user_id = $2`, objectID, userID)
}

// List returns everyone the object is shared with.
func (r *ObjectPermissionRepository) List(ctx context.Context, objectID string) ([]model.ShareEntry, error) {
	return queryAll[model.ShareEntry](ctx, r.db, `
		SELECT p.user_id, u.username, u.email, p.permission, p.created_at
		FROM object_permissions p JOIN users u ON u.id = p.user_id
		WHERE p.object_id = $1 ORDER BY p.created_at`, objectID)
}
