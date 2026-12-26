package storage

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"server/internal/platform/postgresx"
)

// CreateUser inserts a user. Returns ErrUsernameTaken or ErrInvalidUsername
// when the matching constraint rejects the row.
func (s *Store) CreateUser(ctx context.Context, username, passwordHash string) (User, error) {
	const q = `
		INSERT INTO users (username, password_hash)
		VALUES ($1, $2)
		RETURNING id, username, password_hash, created_at, updated_at`

	u, err := scanUser(s.db.QueryRow(ctx, q, username, passwordHash))
	switch {
	case postgresx.IsConstraintViolation(err, postgresx.CodeUniqueViolation, "users_username_key"):
		return User{}, ErrUsernameTaken
	case postgresx.IsConstraintViolation(err, postgresx.CodeCheckViolation, "users_username_format"):
		return User{}, ErrInvalidUsername
	case err != nil:
		return User{}, fmt.Errorf("create user: %w", err)
	}
	return u, nil
}

// GetUserByUsername returns ErrNotFound if there is no such user. Case-sensitive.
func (s *Store) GetUserByUsername(ctx context.Context, username string) (User, error) {
	const q = `
		SELECT id, username, password_hash, created_at, updated_at
		FROM users
		WHERE username = $1`

	u, err := scanUser(s.db.QueryRow(ctx, q, username))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user by username: %w", err)
	}
	return u, nil
}

func scanUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}
