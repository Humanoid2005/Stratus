// Package service holds the coordinator's business logic.
package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

const bcryptCost = 12

// UserService handles sign-up, listing and deletion of users (FR-U01, FR-U02, FR-A03, FR-A04).
type UserService struct {
	store     *repository.Store
	buckets   *BucketService
	lifecycle *ObjectLifecycle
}

func NewUserService(store *repository.Store, buckets *BucketService, lifecycle *ObjectLifecycle) *UserService {
	return &UserService{store: store, buckets: buckets, lifecycle: lifecycle}
}

// SignUp creates a USER account; username, password, email and mobile number are all required.
func (s *UserService) SignUp(ctx context.Context, req model.SignUpRequest) (model.UserResponse, error) {
	if err := util.RequireEmail(req.Email); err != nil {
		return model.UserResponse{}, err
	}
	if err := util.RequirePassword(req.Password, req.Username, req.Email); err != nil {
		return model.UserResponse{}, err
	}
	phone, err := util.NormalizePhone(req.Phone)
	if err != nil {
		return model.UserResponse{}, err
	}
	return s.create(ctx, repository.NewUser{Username: req.Username, Email: strings.TrimSpace(req.Email),
		Phone: phone, Role: model.RoleUser}, req.Password)
}

// CreateAdmin creates the initial ADMIN account (FR-A01); contact details are optional for it.
func (s *UserService) CreateAdmin(ctx context.Context, username, password string) (model.UserResponse, error) {
	return s.create(ctx, repository.NewUser{Username: username, Role: model.RoleAdmin}, password)
}

// create stores the user (with a bcrypt hash of the password, FR-S02) and their personal bucket
// in one transaction.
func (s *UserService) create(ctx context.Context, u repository.NewUser, password string) (model.UserResponse, error) {
	if err := util.RequireUsername(u.Username); err != nil {
		return model.UserResponse{}, err
	}
	if err := util.RequirePassword(password); err != nil {
		return model.UserResponse{}, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return model.UserResponse{}, err
	}
	u.ID, u.PasswordHash = uuid.NewString(), string(hash)
	err = s.store.WithTx(ctx, func(tx *repository.Store) error {
		if err := tx.Users.Insert(ctx, u); err != nil {
			if repository.IsUniqueViolation(err) {
				return apperror.Conflict("username or email is already registered")
			}
			return err
		}
		bucket, err := s.buckets.createPersonal(ctx, tx, u.ID, u.Username)
		if err != nil {
			return err
		}
		return tx.Users.SetPersonalBucket(ctx, u.ID, bucket)
	})
	if err != nil {
		return model.UserResponse{}, err
	}
	user, err := s.Get(ctx, u.ID)
	if err != nil {
		return model.UserResponse{}, err
	}
	return user.ToResponse(), nil
}

func (s *UserService) Get(ctx context.Context, userID string) (*model.User, error) {
	user, err := s.store.Users.FindByID(ctx, userID)
	if err == nil && user == nil {
		err = apperror.NotFound("user not found")
	}
	return user, err
}

func (s *UserService) List(ctx context.Context, limit, offset int) ([]model.UserResponse, error) {
	if limit < 1 || limit > 1000 || offset < 0 {
		return nil, apperror.BadRequest("limit must be 1-1000 and offset >= 0")
	}
	return s.store.Users.List(ctx, limit, offset)
}

// Delete removes a user and everything they own: the buckets they created, every file in them and
// those files' chunks on the workers. Nothing passes to the admin, who must not see user data
// (FR-A02, FR-A04). Keys, sessions and shares cascade. Files they uploaded into other people's
// buckets stay, as those belong to that bucket. Safe to retry if a step fails part-way.
func (s *UserService) Delete(ctx context.Context, userID, actingUserID string) error {
	if userID == actingUserID {
		return apperror.Conflict("admins cannot delete themselves")
	}
	if _, err := s.Get(ctx, userID); err != nil {
		return err
	}
	buckets, err := s.store.Buckets.ListOwnedBy(ctx, userID)
	if err != nil {
		return err
	}
	for _, bucket := range buckets {
		ids, err := s.store.Buckets.ObjectIDs(ctx, bucket)
		if err != nil {
			return err
		}
		for _, id := range ids {
			if err := s.lifecycle.Purge(ctx, id); err != nil {
				return err
			}
		}
		if err := s.store.Buckets.Delete(ctx, bucket); err != nil {
			return err
		}
	}
	return s.store.Users.Delete(ctx, userID)
}
