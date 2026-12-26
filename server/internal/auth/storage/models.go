package storage

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// RefreshToken is one issued refresh token. All tokens of one login share FamilyID (= session id).
type RefreshToken struct {
	ID               uuid.UUID
	UserID           int64
	FamilyID         uuid.UUID
	TokenHash        []byte
	ExpiresAt        time.Time
	SessionExpiresAt time.Time
	RevokedAt        *time.Time
	ReplacedBy       *uuid.UUID
	CreatedAt        time.Time
	UserAgent        string
}

type NewRefreshToken struct {
	UserID           int64
	FamilyID         uuid.UUID
	TokenHash        []byte
	ExpiresAt        time.Time
	SessionExpiresAt time.Time
	UserAgent        string
}
