package service

import (
	"context"
	"errors"
	"testing"

	"mini-crm-api/internal/model"
	"mini-crm-api/internal/repository"
)

type contextAwareAuthStore struct {
	fakeAuthStore
}

func (s *contextAwareAuthStore) GetUserByUsername(ctx context.Context, username string) (*model.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.fakeAuthStore.GetUserByUsername(ctx, username)
}

type contextAwareCustomerStore struct {
	fakeCustomerStore
}

func (s *contextAwareCustomerStore) ListCustomers(ctx context.Context, filter repository.CustomerFilter) ([]model.Customer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return s.fakeCustomerStore.ListCustomers(ctx, filter)
}

type contextAwareUserStore struct {
	fakeAuthStore
}

func (s *contextAwareUserStore) ListUsers(ctx context.Context) ([]model.User, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return nil, nil
}

func TestAuthServicePropagatesCanceledContext(t *testing.T) {
	store := &contextAwareAuthStore{fakeAuthStore: fakeAuthStore{users: map[string]*model.User{}}}
	svc := NewAuthService(store, "secret", 1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, _, err := svc.Login(ctx, "alice", "password123"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Login() error = %v, want context.Canceled", err)
	}
}

func TestCustomerServicePropagatesCanceledContext(t *testing.T) {
	store := &contextAwareCustomerStore{fakeCustomerStore: fakeCustomerStore{customers: map[int64]*model.Customer{}}}
	svc := NewCustomerService(store)
	actor := &model.User{ID: 1, RoleCode: model.RoleManager}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := svc.List(ctx, actor, repository.CustomerFilter{}); !errors.Is(err, context.Canceled) {
		t.Fatalf("List() error = %v, want context.Canceled", err)
	}
}

func TestUserServicePropagatesCanceledContext(t *testing.T) {
	store := &contextAwareUserStore{}
	svc := NewUserService(store)
	actor := &model.User{ID: 1, RoleCode: model.RoleManager}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := svc.List(ctx, actor); !errors.Is(err, context.Canceled) {
		t.Fatalf("List() error = %v, want context.Canceled", err)
	}
}
