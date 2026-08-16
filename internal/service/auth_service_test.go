package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"mini-crm-api/internal/model"
	"mini-crm-api/internal/pkg/password"
)

type fakeAuthStore struct {
	users map[string]*model.User
}

func (f *fakeAuthStore) GetUserByUsername(_ context.Context, username string) (*model.User, error) {
	user, ok := f.users[username]
	if !ok {
		return nil, sqlErrNoRows
	}
	return user, nil
}

func (f *fakeAuthStore) GetUserByID(_ context.Context, id int64) (*model.User, error) {
	for _, user := range f.users {
		if user.ID == id {
			return user, nil
		}
	}
	return nil, sqlErrNoRows
}

var sqlErrNoRows = errors.New("sql: no rows in result set")

func TestAuthServiceLoginAndAuthenticate(t *testing.T) {
	hash, err := password.Hash("password123")
	if err != nil {
		t.Fatalf("password.Hash() error = %v", err)
	}
	store := &fakeAuthStore{users: map[string]*model.User{
		"alice": {ID: 7, Username: "alice", PasswordHash: hash, RoleCode: model.RoleSales},
	}}
	svc := NewAuthService(store, "test-secret", time.Hour)

	tokenString, user, err := svc.Login(context.Background(), "alice", "password123")
	if err != nil {
		t.Fatalf("Login() error = %v", err)
	}
	if user.ID != 7 {
		t.Fatalf("user.ID = %d, want 7", user.ID)
	}

	authenticated, err := svc.Authenticate(context.Background(), tokenString)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if authenticated.ID != 7 {
		t.Fatalf("authenticated.ID = %d, want 7", authenticated.ID)
	}
}

func TestAuthServiceLoginRejectsWrongPassword(t *testing.T) {
	hash, err := password.Hash("password123")
	if err != nil {
		t.Fatalf("password.Hash() error = %v", err)
	}
	store := &fakeAuthStore{users: map[string]*model.User{
		"alice": {ID: 7, Username: "alice", PasswordHash: hash, RoleCode: model.RoleSales},
	}}
	svc := NewAuthService(store, "test-secret", time.Hour)

	if _, _, err := svc.Login(context.Background(), "alice", "bad"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login() error = %v, want ErrInvalidCredentials", err)
	}
}
