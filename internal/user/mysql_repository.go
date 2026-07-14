package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const insertUserQuery = `
INSERT INTO users (email, password_hash)
VALUES (?, ?)`

// MySQLRepository persists user accounts in MySQL.
type MySQLRepository struct {
	database *sql.DB
}

func NewMySQLRepository(database *sql.DB) MySQLRepository {
	return MySQLRepository{database: database}
}

func (repository MySQLRepository) Create(ctx context.Context, email, passwordHash string) (User, error) {
	result, err := repository.database.ExecContext(ctx, insertUserQuery, email, passwordHash)
	if err != nil {
		return User{}, fmt.Errorf("insert user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return User{}, fmt.Errorf("read inserted user id: %w", err)
	}

	return User{
		ID:     uint64(id),
		Email:  email,
		Status: StatusNormal,
	}, nil
}

func (repository MySQLRepository) FindByEmail(ctx context.Context, email string) (AuthenticationRecord, error) {
	const query = `SELECT id, email, password_hash, status FROM users WHERE email = ?`

	var record AuthenticationRecord
	err := repository.database.QueryRowContext(ctx, query, email).Scan(
		&record.ID,
		&record.Email,
		&record.PasswordHash,
		&record.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AuthenticationRecord{}, ErrUserNotFound
	}
	if err != nil {
		return AuthenticationRecord{}, fmt.Errorf("find user by email: %w", err)
	}
	return record, nil
}
