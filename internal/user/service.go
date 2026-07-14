package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/lzdach/idc-platform/internal/auth"
)

const StatusNormal = "NORMAL"

// User is a platform user account.
type User struct {
	ID     uint64
	Email  string
	Status string
}

// Repository persists user accounts.
type Repository interface {
	Create(ctx context.Context, email, passwordHash string) (User, error)
}

// AuthenticationRecord contains the secret material needed to verify a login.
type AuthenticationRecord struct {
	User
	PasswordHash string
}

// AuthenticationRepository looks up credentials by email.
type AuthenticationRepository interface {
	FindByEmail(ctx context.Context, email string) (AuthenticationRecord, error)
}

type UserStore interface {
	Repository
	AuthenticationRepository
}

// Service contains user registration use cases.
type Service struct {
	repository UserStore
}

func NewService(repository UserStore) Service {
	return Service{repository: repository}
}

// Register creates a normal user account with an Argon2id password hash.
func (service Service) Register(ctx context.Context, email, password string) (User, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	address, err := mail.ParseAddress(normalizedEmail)
	if err != nil || address.Address != normalizedEmail {
		return User{}, fmt.Errorf("invalid email address")
	}
	if password == "" {
		return User{}, fmt.Errorf("password must not be empty")
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return User{}, fmt.Errorf("hash password: %w", err)
	}

	return service.repository.Create(ctx, normalizedEmail, passwordHash)
}

var ErrUserNotFound = errors.New("user not found")

// Authenticate verifies a user's email and password.
func (service Service) Authenticate(ctx context.Context, email, password string) (User, error) {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	record, err := service.repository.FindByEmail(ctx, normalizedEmail)
	if err != nil {
		return User{}, err
	}

	valid, err := auth.VerifyPassword(record.PasswordHash, password)
	if err != nil {
		return User{}, fmt.Errorf("verify password: %w", err)
	}
	if !valid {
		return User{}, fmt.Errorf("invalid credentials")
	}
	return record.User, nil
}
