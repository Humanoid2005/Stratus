package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// APIKeyService creates, lists and revokes API keys (FR-U03 to FR-U07, FR-A05).
type APIKeyService struct {
	store         *repository.Store
	maxActiveKeys int
}

func NewAPIKeyService(store *repository.Store, maxActiveKeys int) *APIKeyService {
	return &APIKeyService{store: store, maxActiveKeys: maxActiveKeys}
}

// CreateForUser issues a new key for a signed-in user after re-checking their password.
// Keys are never created automatically; users create them from the API keys page (FR-U03).
func (s *APIKeyService) CreateForUser(ctx context.Context, userID string, req model.CreateKeyRequest) (model.APIKeyCreated, error) {
	user, err := s.store.Users.FindByID(ctx, userID)
	if err != nil {
		return model.APIKeyCreated{}, err
	}
	if user == nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return model.APIKeyCreated{}, apperror.BadRequest("password is incorrect")
	}
	return s.Create(ctx, user.ID, util.GenerateAPIKey())
}

// Create stores the hash of rawKey. The user row is locked so concurrent requests
// cannot exceed the active-key limit.
func (s *APIKeyService) Create(ctx context.Context, userID, rawKey string) (model.APIKeyCreated, error) {
	result := model.APIKeyCreated{KeyID: uuid.NewString(), APIKey: rawKey}
	err := s.store.WithTx(ctx, func(tx *repository.Store) error {
		user, err := tx.Users.FindByIDForUpdate(ctx, userID)
		if err != nil {
			return err
		}
		if user == nil {
			return apperror.NotFound("user not found")
		}
		active, err := tx.Keys.CountActive(ctx, userID)
		if err != nil {
			return err
		}
		if active >= int64(s.maxActiveKeys) {
			return apperror.Conflict(fmt.Sprintf("a user can have at most %d active API keys", s.maxActiveKeys))
		}
		result.CreatedAt, err = tx.Keys.Insert(ctx, result.KeyID, userID, util.HashAPIKey(rawKey))
		return err
	})
	return result, err
}

func (s *APIKeyService) List(ctx context.Context, userID string) ([]model.APIKeyInfo, error) {
	return s.store.Keys.ListByUser(ctx, userID)
}

// Revoke takes effect immediately because every request re-checks the key (FR-U06).
func (s *APIKeyService) Revoke(ctx context.Context, userID, keyID string) error {
	updated, err := s.store.Keys.Revoke(ctx, keyID, userID)
	if err == nil && updated == 0 {
		err = apperror.NotFound("active API key not found")
	}
	return err
}
