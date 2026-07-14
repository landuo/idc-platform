package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/lzdach/idc-platform/internal/user"
)

type registrationServiceStub struct {
	registeredEmail    string
	registeredPassword string
}

func (stub *registrationServiceStub) Register(_ context.Context, email, password string) (user.User, error) {
	stub.registeredEmail = email
	stub.registeredPassword = password
	return user.User{ID: 42, Email: "user@example.com", Status: user.StatusNormal}, nil
}

func TestRegisterCreatesUser(t *testing.T) {
	service := &registrationServiceStub{}
	router := NewRouter(service)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"email":"User@example.com","password":"correct horse battery staple"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if service.registeredEmail != "User@example.com" {
		t.Fatalf("registered email = %q", service.registeredEmail)
	}
	if service.registeredPassword != "correct horse battery staple" {
		t.Fatalf("registration password was not forwarded")
	}
	if body := response.Body.String(); !strings.Contains(body, `"id":42`) || strings.Contains(body, "password") {
		t.Fatalf("unexpected response body: %s", body)
	}
}
