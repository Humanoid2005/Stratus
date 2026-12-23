package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// deletingGrace is how long a DELETING object may stay before cleanup finishes the delete
// (only happens if the coordinator stopped mid-delete).
const deletingGrace = 5 * time.Minute

// Cleaner removes abandoned uploads, finishes interrupted deletes (FR-S13) and drops expired sessions.
type Cleaner struct {
	store          *repository.Store
	lifecycle      *ObjectLifecycle
	pendingTimeout time.Duration
}

func NewCleaner(store *repository.Store, lifecycle *ObjectLifecycle, pendingTimeout time.Duration) *Cleaner {
	return &Cleaner{store: store, lifecycle: lifecycle, pendingTimeout: pendingTimeout}
}

func (c *Cleaner) Run(ctx context.Context) error {
	if err := c.store.Sessions.DeleteExpired(ctx); err != nil {
		return err
	}
	if err := c.purgeStuck(ctx, model.ObjectPending, c.pendingTimeout); err != nil {
		return err
	}
	return c.purgeStuck(ctx, model.ObjectDeleting, deletingGrace)
}

func (c *Cleaner) purgeStuck(ctx context.Context, status model.ObjectStatus, age time.Duration) error {
	ids, err := c.store.Objects.FindStuck(ctx, status, time.Now().Add(-age))
	if err != nil {
		return err
	}
	for _, id := range ids {
		slog.Info("cleaning up stuck object", "object", id, "status", status)
		if err := c.lifecycle.Purge(ctx, id); err != nil {
			slog.Error("cleanup failed", "object", id, "error", err)
		}
	}
	return nil
}
