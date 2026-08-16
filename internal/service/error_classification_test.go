package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"mini-crm-api/internal/model"
	"mini-crm-api/internal/pkg/apperr"
)

type missingUserAuthStore struct {
	fakeAuthStore
}

func (s *missingUserAuthStore) GetUserByUsername(context.Context, string) (*model.User, error) {
	return nil, sql.ErrNoRows
}

type missingCustomerStore struct {
	fakeCustomerStore
}

func (s *missingCustomerStore) GetCustomer(context.Context, int64) (*model.Customer, error) {
	return nil, sql.ErrNoRows
}

func TestAuthServiceMissingUserMapsToInvalidCredentials(t *testing.T) {
	store := &missingUserAuthStore{}
	svc := NewAuthService(store, "secret", 1)

	_, _, err := svc.Login(context.Background(), "missing", "password")
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}

func TestCustomerServiceMissingCustomerMapsToNotFound(t *testing.T) {
	store := &missingCustomerStore{fakeCustomerStore: fakeCustomerStore{customers: map[int64]*model.Customer{}}}
	svc := NewCustomerService(store)
	actor := &model.User{ID: 1, RoleCode: model.RoleManager}

	if _, err := svc.Get(context.Background(), actor, 123); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("Get() error = %v, want ErrNotFound", err)
	}
}
