package user

import (
	"context"
	"testing"

	"github.com/lzdach/idc-platform/internal/auth"
)

type authenticationRepositoryStub struct {
	record AuthenticationRecord
}

func (stub authenticationRepositoryStub) Create(_ context.Context, _ string, _ string) (User, error) {
	return User{}, nil
}

func (stub authenticationRepositoryStub) FindByEmail(_ context.Context, email string) (AuthenticationRecord, error) {
	if email != "user@example.com" {
		return AuthenticationRecord{}, ErrUserNotFound
	}
	return stub.record, nil
}

func TestAuthenticateAcceptsCorrectPassword(t *testing.T) {
	hash, err := auth.HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	service := NewService(authenticationRepositoryStub{record: AuthenticationRecord{
		User:         User{ID: 42, Email: "user@example.com", Status: StatusNormal},
		PasswordHash: hash,
	}})

	authenticated, err := service.Authenticate(context.Background(), "USER@example.com", "correct horse battery staple")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if authenticated.ID != 42 {
		t.Fatalf("ID = %d, want 42", authenticated.ID)
	}
}
