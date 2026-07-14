package auth

import (
	"testing"
)

func TestTokenManagerIssuesAndParsesAccessToken(t *testing.T) {
	manager, err := NewTokenManager("test-secret-with-at-least-32-bytes")
	if err != nil {
		t.Fatalf("NewTokenManager() error = %v", err)
	}

	token, err := manager.IssueAccessToken(42, "user@example.com")
	if err != nil {
		t.Fatalf("IssueAccessToken() error = %v", err)
	}

	claims, err := manager.ParseAccessToken(token)
	if err != nil {
		t.Fatalf("ParseAccessToken() error = %v", err)
	}
	id, err := claims.UserID()
	if err != nil {
		t.Fatalf("UserID() error = %v", err)
	}
	if id != 42 {
		t.Fatalf("UserID = %d, want 42", id)
	}
	if claims.Email != "user@example.com" {
		t.Fatalf("Email = %q, want %q", claims.Email, "user@example.com")
	}
}
