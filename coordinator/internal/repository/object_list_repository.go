package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// ObjectListRepository lists objects with filters and keyset pagination (FR-U25, FR-U26).
type ObjectListRepository struct{ db DBTX }

// ListCriteria filters a listing. ReaderID restricts to buckets that user can read
// (used when no bucket is given and the caller is not an admin). SharedWith lists only files
// shared directly with that user, with who shared each one and when.
type ListCriteria struct {
	Bucket     string
	ReaderID   string
	SharedWith string
	Prefix     string
	Cursor     *util.PageCursor
	Limit      int
}

func (r *ObjectListRepository) List(ctx context.Context, c ListCriteria) ([]model.ObjectSummary, error) {
	var sql strings.Builder
	args := []any{}
	param := func(value any) string {
		args = append(args, value)
		return fmt.Sprintf("$%d", len(args))
	}
	if c.SharedWith != "" {
		sql.WriteString(`SELECT o.id, o.name, o.bucket, o.size, o.content_type, o.created_at,
			u.username AS shared_by, p.created_at AS shared_at, p.permission
			FROM objects o JOIN object_permissions p ON p.object_id = o.id AND p.user_id = ` + param(c.SharedWith) + `
			LEFT JOIN users u ON u.id = p.granted_by WHERE o.status = 'COMPLETE'`)
	} else {
		sql.WriteString(`SELECT o.id, o.name, o.bucket, o.size, o.content_type, o.created_at,
			NULL::text AS shared_by, NULL::timestamptz AS shared_at, NULL::text AS permission FROM objects o WHERE o.status = 'COMPLETE'`)
		if c.Bucket != "" {
			sql.WriteString(" AND o.bucket = " + param(c.Bucket))
		} else if c.ReaderID != "" {
			sql.WriteString(" AND o.bucket IN (SELECT bucket FROM bucket_permissions WHERE user_id = " + param(c.ReaderID) + ")")
		}
	}
	if c.Prefix != "" {
		sql.WriteString(` AND o.name LIKE ` + param(escapeLike(c.Prefix)+"%") + ` ESCAPE '\'`)
	}
	if c.Cursor != nil {
		sql.WriteString(" AND (o.created_at, o.id) > (" + param(c.Cursor.CreatedAt) + ", " + param(c.Cursor.ID) + ")")
	}
	sql.WriteString(" ORDER BY o.created_at, o.id LIMIT " + param(c.Limit))
	return queryAll[model.ObjectSummary](ctx, r.db, sql.String(), args...)
}

func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}
