package user

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestMySQLRepositoryCreateInsertsNormalUser(t *testing.T) {
	database, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New() error = %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })

	repository := NewMySQLRepository(database)
	mock.ExpectExec("INSERT INTO users").
		WithArgs("user@example.com", "password-hash").
		WillReturnResult(sqlmock.NewResult(42, 1))

	created, err := repository.Create(context.Background(), "user@example.com", "password-hash")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID != 42 {
		t.Fatalf("ID = %d, want 42", created.ID)
	}
	if created.Status != StatusNormal {
		t.Fatalf("Status = %q, want %q", created.Status, StatusNormal)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("unmet SQL expectation: %v", err)
	}
}
