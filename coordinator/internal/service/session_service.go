package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/humanoid/mini-cloud-store/coordinator/internal/apperror"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/model"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/repository"
	"github.com/humanoid/mini-cloud-store/coordinator/internal/util"
)

// SessionService logs users in and out of the web UI. Sessions are separate from API keys:
// users only get an API key when they create one themselves.
type SessionService struct {
	store *repository.Store
	ttl   time.Duration
}

func NewSessionService(store *repository.Store, ttl time.Duration) *SessionService {
	return &SessionService{store: store, ttl: ttl}
}

// Login checks the password and issues a session token that expires after the TTL.
func (s *SessionService) Login(ctx context.Context, req model.LoginRequest) (model.SessionCreated, error) {
	user, err := authenticate(ctx, s.store, req.Login, req.Password)
	if err != nil {
		return model.SessionCreated{}, err
	}
	token := util.GenerateSessionToken()
	expires := time.Now().Add(s.ttl)
	if err := s.store.Sessions.Insert(ctx, uuid.NewString(), user.ID, util.HashAPIKey(token), expires); err != nil {
		return model.SessionCreated{}, err
	}
	return model.SessionCreated{Token: token, ExpiresAt: expires, User: user.ToResponse()}, nil
}

// Logout ends the session; unknown tokens are ignored.
func (s *SessionService) Logout(ctx context.Context, token string) error {
	return s.store.Sessions.Delete(ctx, util.HashAPIKey(token))
}

// authenticate finds the user by username or email and checks the password.
func authenticate(ctx context.Context, store *repository.Store, login, password string) (*model.User, error) {
	invalid := apperror.Unauthorized("invalid username/email or password")
	if login == "" || password == "" {
		return nil, invalid
	}
	user, err := store.Users.FindByLogin(ctx, login)
	if err != nil {
		return nil, err
	}
	if user == nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, invalid
	}
	return user, nil
}
