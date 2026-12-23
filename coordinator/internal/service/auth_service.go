package service

import (
	"context"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// AuthService resolves session tokens and API keys to users and reports bucket access for the Request Service
// (AUTH sequence, FR-U08, FR-U15).
type AuthService struct {
	store *repository.Store
}

func NewAuthService(store *repository.Store) *AuthService {
	return &AuthService{store: store}
}

// Verify accepts either a web session token or an API key.
func (s *AuthService) Verify(ctx context.Context, token string) (model.AuthUser, error) {
	if token == "" {
		return model.AuthUser{}, apperror.Unauthorized("missing credentials")
	}
	hash := util.HashAPIKey(token)
	user, err := s.store.Keys.FindUserByActiveKeyHash(ctx, hash)
	if err == nil && user == nil {
		user, err = s.store.Sessions.FindUserByActiveToken(ctx, hash)
	}
	if err != nil {
		return model.AuthUser{}, err
	}
	if user == nil {
		return model.AuthUser{}, apperror.Unauthorized("invalid, expired or revoked credentials")
	}
	return model.AuthUser{UserID: user.ID, Username: user.Username, Email: user.Email, Role: user.Role}, nil
}

// Access finds the target bucket (from the object, the given name, or the user's personal bucket)
// and the user's permission: the strongest of the bucket permission, any shared folder that
// contains the object or path (FR-U39), and, for an object, a share of that file (FR-U32).
// path is an object name or folder path inside the bucket; empty means the bucket itself.
// Missing buckets or complete objects return 404.
func (s *AuthService) Access(ctx context.Context, userID, bucket, objectID, path string) (model.AccessResponse, error) {
	target, objectName, err := s.resolveBucket(ctx, userID, bucket, objectID)
	if err != nil {
		return model.AccessResponse{}, err
	}
	if objectID != "" {
		path = objectName
	}
	permission, err := s.store.Permissions.Find(ctx, target, userID)
	if err == nil && path != "" {
		var folder *model.Permission
		folder, err = s.store.FolderShares.FindCovering(ctx, target, path, userID)
		permission = model.HigherPermission(permission, folder)
	}
	if err == nil && objectID != "" {
		var file *model.Permission
		file, err = s.store.FileShares.Find(ctx, objectID, userID)
		permission = model.HigherPermission(permission, file)
	}
	return model.AccessResponse{Bucket: target, Permission: permission}, err
}

// resolveBucket returns the bucket to check and, for an object, its name.
func (s *AuthService) resolveBucket(ctx context.Context, userID, bucket, objectID string) (string, string, error) {
	if objectID != "" {
		object, err := s.store.Objects.FindComplete(ctx, objectID)
		if err != nil {
			return "", "", err
		}
		if object == nil {
			return "", "", apperror.NotFound("object not found")
		}
		return object.Bucket, object.Name, nil
	}
	if bucket == "" {
		user, err := s.store.Users.FindByID(ctx, userID)
		if err != nil {
			return "", "", err
		}
		if user == nil || user.PersonalBucket == nil {
			return "", "", apperror.NotFound("user has no personal bucket")
		}
		bucket = *user.PersonalBucket
	}
	exists, err := s.store.Buckets.Exists(ctx, bucket)
	if err == nil && !exists {
		err = apperror.NotFound("bucket not found: " + bucket)
	}
	return bucket, "", err
}
