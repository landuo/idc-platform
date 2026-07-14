package user

import (
	"context"
	"testing"

	"github.com/lzdach/idc-platform/internal/auth"
)

type recordingRepository struct {
	email        string
	passwordHash string
}

func (repository *recordingRepository) Create(_ context.Context, email, passwordHash string) (User, error) {
	repository.email = email
	repository.passwordHash = passwordHash
	return User{ID: 1, Email: email, Status: StatusNormal}, nil
}

func (repository *recordingRepository) FindByEmail(_ context.Context, _ string) (AuthenticationRecord, error) {
	return AuthenticationRecord{}, ErrUserNotFound
}

func TestRegisterNormalizesEmailAndStoresArgon2idHash(t *testing.T) {
	repository := &recordingRepository{}
	service := NewService(repository)

	registered, err := service.Register(context.Background(), "  User@Example.COM ", "correct horse battery staple")
	if err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	if registered.Email != "user@example.com" {
		t.Fatalf("Email = %q, want %q", registered.Email, "user@example.com")
	}
	if repository.email != "user@example.com" {
		t.Fatalf("stored email = %q, want normalized address", repository.email)
	}
	valid, err := auth.VerifyPassword(repository.passwordHash, "correct horse battery staple")
	if err != nil {
		t.Fatalf("VerifyPassword() error = %v", err)
	}
	if !valid {
		t.Fatal("stored password hash does not verify")
	}
}
