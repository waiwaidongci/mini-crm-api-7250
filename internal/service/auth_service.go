package service

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"mini-crm-api/internal/model"
	"mini-crm-api/internal/pkg/apperr"
	"mini-crm-api/internal/pkg/password"
	"mini-crm-api/internal/pkg/token"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type AuthUserStore interface {
	GetUserByUsername(ctx context.Context, username string) (*model.User, error)
	GetUserByID(ctx context.Context, id int64) (*model.User, error)
}

type AuthService struct {
	store  AuthUserStore
	secret []byte
	ttl    time.Duration
}

func NewAuthService(store AuthUserStore, secret string, ttl time.Duration) *AuthService {
	return &AuthService{store: store, secret: []byte(secret), ttl: ttl}
}

func (s *AuthService) Login(ctx context.Context, username, plainPassword string) (string, *model.User, error) {
	user, err := s.store.GetUserByUsername(ctx, username)
	err = normalizeDBError(err)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil, ErrInvalidCredentials
	}
	if err != nil {
		return "", nil, err
	}
	if !password.Verify(user.PasswordHash, plainPassword) {
		return "", nil, ErrInvalidCredentials
	}

	tokenString, err := token.Generate(s.secret, user.ID, s.ttl)
	if err != nil {
		return "", nil, err
	}
	return tokenString, user, nil
}

func (s *AuthService) Authenticate(ctx context.Context, tokenString string) (*model.User, error) {
	claims, err := token.Parse(s.secret, tokenString)
	if err != nil {
		return nil, err
	}
	user, err := s.store.GetUserByID(ctx, claims.Sub)
	err = normalizeDBError(err)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, apperr.ErrForbidden
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}
