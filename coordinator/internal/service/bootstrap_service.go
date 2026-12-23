package service

import (
	"context"
	"log/slog"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/config"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
)

// CreateInitialAdmin creates the admin account when there are no users yet (FR-A01). The admin
// signs in with username and password like everyone else. An API key is created only if
// ADMIN_API_KEY is set, e.g. for scripts.
func CreateInitialAdmin(ctx context.Context, cfg config.Config, store *repository.Store,
	users *UserService, keys *APIKeyService) error {
	count, err := store.Users.Count(ctx)
	if err != nil || count > 0 || cfg.AdminUsername == "" {
		return err
	}
	admin, err := users.CreateAdmin(ctx, cfg.AdminUsername, cfg.AdminPassword)
	if err != nil {
		return err
	}
	slog.Info("created initial admin", "username", cfg.AdminUsername)
	if cfg.AdminAPIKey == "" {
		return nil
	}
	_, err = keys.Create(ctx, admin.UserID, cfg.AdminAPIKey)
	if err == nil {
		slog.Info("created the configured admin API key")
	}
	return err
}
