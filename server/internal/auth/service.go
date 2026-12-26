package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"server/internal/auth/storage"
)

// Service errors. The handler maps them to HTTP responses.
var (
	ErrInvalidUsername = errors.New("invalid username")
	ErrInvalidPassword = errors.New("invalid password")
	ErrUsernameTaken   = errors.New("username taken")
)

var usernameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)

const (
	minPasswordLen = 8
	maxPasswordLen = 128
)

// argon2id parameters, RFC 9106 second recommended option.
const (
	argonMemory      = 64 * 1024 // KiB = 64 MiB
	argonIterations  = 3
	argonParallelism = 4
	argonSaltLen     = 16
	argonKeyLen      = 32
)

type Service struct {
	store *storage.Store
}

func NewService(store *storage.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Register(ctx context.Context, username, password string) (storage.User, error) {
	if !usernameRe.MatchString(username) {
		return storage.User{}, ErrInvalidUsername
	}
	if n := utf8.RuneCountInString(password); n < minPasswordLen || n > maxPasswordLen {
		return storage.User{}, ErrInvalidPassword
	}

	hash, err := hashPassword(password)
	if err != nil {
		return storage.User{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.store.CreateUser(ctx, username, hash)
	switch {
	case errors.Is(err, storage.ErrUsernameTaken):
		return storage.User{}, ErrUsernameTaken
	case errors.Is(err, storage.ErrInvalidUsername):
		return storage.User{}, ErrInvalidUsername
	case err != nil:
		return storage.User{}, fmt.Errorf("register: %w", err)
	}
	return user, nil
}

// hashPassword returns an argon2id hash in PHC string format:
// $argon2id$v=19$m=65536,t=3,p=4$<salt base64>$<key base64>
// Parameters and salt are stored in the string, so they can change later
// without breaking existing hashes.
func hashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	key := argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonParallelism, argonKeyLen)

	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonIterations, argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}
