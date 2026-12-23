package service

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

const (
	defaultPageSize = 50
	maxPageSize     = 1000
)

// ObjectQuery lists objects and reads or patches their metadata without touching workers
// (FR-U25 to FR-U29).
type ObjectQuery struct {
	store *repository.Store
}

func NewObjectQuery(store *repository.Store) *ObjectQuery {
	return &ObjectQuery{store: store}
}

// ListRequest filters a listing; Role decides whether all buckets are visible. Shared lists only
// files shared directly with the user (FR-U34).
type ListRequest struct {
	UserID string
	Shared bool
	Bucket string
	Prefix string
	Cursor string
	Limit  int
}

func (q *ObjectQuery) List(ctx context.Context, req ListRequest) (model.ObjectPage, error) {
	limit := req.Limit
	if limit == 0 {
		limit = defaultPageSize
	}
	if limit < 1 || limit > maxPageSize {
		return model.ObjectPage{}, apperror.BadRequest("limit must be 1-1000")
	}
	cursor, err := util.DecodeCursor(req.Cursor)
	if err != nil {
		return model.ObjectPage{}, err
	}
	criteria := repository.ListCriteria{Bucket: req.Bucket, Prefix: req.Prefix, Cursor: cursor, Limit: limit + 1}
	switch {
	case req.Shared:
		criteria.SharedWith = req.UserID
	case req.Bucket == "": // only buckets I was given access to, admins included (FR-A02)
		criteria.ReaderID = req.UserID
	}
	items, err := q.store.ObjectList.List(ctx, criteria)
	if err != nil {
		return model.ObjectPage{}, err
	}
	page := model.ObjectPage{Items: items, HasMore: len(items) > limit}
	if page.HasMore {
		page.Items = items[:limit]
		last := page.Items[limit-1]
		next := util.PageCursor{CreatedAt: last.CreatedAt, ID: last.ObjectID}.Encode()
		page.NextCursor = &next
	}
	if page.Items == nil {
		page.Items = []model.ObjectSummary{}
	}
	page.Count = len(page.Items)
	return page, nil
}

// Metadata returns system and custom metadata (FR-U27).
func (q *ObjectQuery) Metadata(ctx context.Context, objectID string) (model.ObjectMetadataResponse, error) {
	object, err := q.store.Objects.FindComplete(ctx, objectID)
	if err != nil || object == nil {
		return model.ObjectMetadataResponse{}, firstErr(err, apperror.NotFound("object not found"))
	}
	custom, err := q.store.Metadata.Find(ctx, objectID)
	return model.NewObjectMetadata(*object, custom), err
}

// PatchMetadata upserts custom pairs and bumps updated_at in one transaction (FR-U28, FR-S16).
func (q *ObjectQuery) PatchMetadata(ctx context.Context, objectID string, raw map[string]any) (model.ObjectMetadataResponse, error) {
	metadata, err := util.RequireMetadata(raw)
	if err != nil {
		return model.ObjectMetadataResponse{}, err
	}
	err = q.store.WithTx(ctx, func(tx *repository.Store) error {
		object, err := tx.Objects.FindCompleteForUpdate(ctx, objectID)
		if err != nil || object == nil {
			return firstErr(err, apperror.NotFound("object not found"))
		}
		if err := tx.Metadata.UpsertAll(ctx, objectID, metadata); err != nil {
			return err
		}
		return tx.Objects.Touch(ctx, objectID)
	})
	if err != nil {
		return model.ObjectMetadataResponse{}, err
	}
	return q.Metadata(ctx, objectID)
}
