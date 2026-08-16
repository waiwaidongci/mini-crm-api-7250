package service

import (
	"context"

	"mini-crm-api/internal/model"
	"mini-crm-api/internal/pkg/apperr"
)

type UserStore interface {
	AuthUserStore
	ListUsers(ctx context.Context) ([]model.User, error)
}

type UserService struct {
	store UserStore
}

func NewUserService(store UserStore) *UserService {
	return &UserService{store: store}
}

func (s *UserService) List(ctx context.Context, actor *model.User) ([]model.User, error) {
	if !actor.IsManager() {
		return nil, apperr.ErrForbidden
	}
	users, err := s.store.ListUsers(ctx)
	return users, normalizeDBError(err)
}
