package auth

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/crypto/argon2"

	"server/internal/auth/storage"
)

// Service errors. The handler maps them to HTTP responses.
var (
	ErrInvalidUsername    = errors.New("invalid username")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrUsernameTaken      = errors.New("username taken")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid refresh token")
)

var usernameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)

const (
	minPasswordLen = 8
	maxPasswordLen = 128

	maxUserAgentLen = 512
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
	store     *storage.Store
	cfg       Config
	keyID     string
	dummyHash string
}

func NewService(store *storage.Store, cfg Config) (*Service, error) {
	dummyHash, err := hashPassword("dummy-password-for-timing")
	if err != nil {
		return nil, fmt.Errorf("create dummy hash: %w", err)
	}
	return &Service{
		store:     store,
		cfg:       cfg,
		keyID:     keyID(cfg.PrivateKey.Public().(ed25519.PublicKey)),
		dummyHash: dummyHash,
	}, nil
}

type Session struct {
	UserID           int64
	AccessToken      string
	AccessTokenTTL   time.Duration
	RefreshToken     string
	RefreshExpiresAt time.Time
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

func (s *Service) Login(ctx context.Context, username, password, userAgent string) (Session, error) {
	if utf8.RuneCountInString(password) > maxPasswordLen {
		return Session{}, ErrInvalidCredentials // don't spend argon2 time on huge inputs
	}

	user, err := s.store.GetUserByUsername(ctx, username)
	if errors.Is(err, storage.ErrNotFound) {
		_, _ = verifyPassword(s.dummyHash, password)
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, fmt.Errorf("login: %w", err)
	}

	ok, err := verifyPassword(user.PasswordHash, password)
	if err != nil {
		return Session{}, fmt.Errorf("login: verify password: %w", err)
	}
	if !ok {
		return Session{}, ErrInvalidCredentials
	}

	newFamilyID, err := uuid.NewV7()
	if err != nil {
		return Session{}, fmt.Errorf("login: new session id: %w", err)
	}
	raw, hash := newRefreshToken()
	now := time.Now()
	sessionExpiresAt := now.Add(s.cfg.SessionMaxTTL)

	token, err := s.store.CreateRefreshToken(ctx, storage.NewRefreshToken{
		UserID:           user.ID,
		FamilyID:         newFamilyID,
		TokenHash:        hash,
		ExpiresAt:        earliest(now.Add(s.cfg.RefreshTokenTTL), sessionExpiresAt),
		SessionExpiresAt: sessionExpiresAt,
		UserAgent:        sanitizeUserAgent(userAgent),
	})
	if err != nil {
		return Session{}, fmt.Errorf("login: %w", err)
	}

	return s.sessionFromFamilyID(user.ID, newFamilyID, raw, token.ExpiresAt, now)
}

type refreshOutcome int

const (
	refreshRejected refreshOutcome = iota
	refreshRotated
	refreshGraced
	refreshReused
)

// Refresh rotates a refresh token: the presented token is revoked and replaced
// by a new one in the same family. Presenting an already rotated token outside
// the grace period revokes the whole family (reuse detection).
func (s *Service) Refresh(ctx context.Context, refreshToken, userAgent string) (Session, error) {
	if refreshToken == "" {
		return Session{}, ErrInvalidToken
	}
	oldHash := hashRefreshToken(refreshToken)
	newRaw, newHash := newRefreshToken()

	var (
		outcome refreshOutcome
		old     storage.RefreshToken
		next    storage.RefreshToken
	)

	err := s.store.InTx(ctx, func(tx *storage.Store) error {
		var err error
		old, err = tx.GetRefreshTokenByHashForUpdate(ctx, oldHash)
		if errors.Is(err, storage.ErrNotFound) {
			outcome = refreshRejected
			return nil
		}
		if err != nil {
			return err
		}

		now := time.Now()
		if now.After(old.ExpiresAt) || now.After(old.SessionExpiresAt) {
			outcome = refreshRejected
			return nil
		}

		if old.RevokedAt != nil && old.ReplacedBy == nil {
			outcome = refreshRejected
			return nil
		}

		if old.RevokedAt != nil {
			if now.Sub(*old.RevokedAt) <= s.cfg.RefreshReuseGrace {
				active, err := tx.HasActiveRefreshToken(ctx, old.FamilyID)
				if err != nil {
					return err
				}
				if active {
					outcome = refreshGraced
					return nil
				}
			}
			if _, err := tx.RevokeRefreshTokenFamily(ctx, old.FamilyID); err != nil {
				return err
			}
			outcome = refreshReused
			return nil
		}

		next, err = tx.CreateRefreshToken(ctx, storage.NewRefreshToken{
			UserID:           old.UserID,
			FamilyID:         old.FamilyID,
			TokenHash:        newHash,
			ExpiresAt:        earliest(now.Add(s.cfg.RefreshTokenTTL), old.SessionExpiresAt),
			SessionExpiresAt: old.SessionExpiresAt, // copied: absolute limit never moves
			UserAgent:        sanitizeUserAgent(userAgent),
		})
		if err != nil {
			return err
		}
		outcome = refreshRotated
		return tx.MarkRefreshTokenReplaced(ctx, old.ID, next.ID)
	})
	if err != nil {
		return Session{}, fmt.Errorf("refresh: %w", err)
	}

	now := time.Now()
	switch outcome {
	case refreshRotated:
		return s.sessionFromFamilyID(old.UserID, old.FamilyID, newRaw, next.ExpiresAt, now)
	case refreshGraced:
		return s.sessionFromFamilyID(old.UserID, old.FamilyID, "", time.Time{}, now)
	case refreshReused:
		slog.WarnContext(ctx, "refresh token reuse detected, session revoked",
			"user_id", old.UserID, "session_id", old.FamilyID)
		return Session{}, ErrInvalidToken
	default:
		return Session{}, ErrInvalidToken
	}
}

// Logout revokes the whole session of the given refresh token. Idempotent:
// an empty, unknown or already revoked token is not an error.
func (s *Service) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	if _, err := s.store.RevokeRefreshTokenFamilyByHash(ctx, hashRefreshToken(refreshToken)); err != nil {
		return fmt.Errorf("logout: %w", err)
	}
	return nil
}

func (s *Service) sessionFromFamilyID(userID int64, familyID uuid.UUID, refreshRaw string, refreshExpiresAt, now time.Time) (Session, error) {
	access, err := s.issueAccessToken(userID, familyID, now)
	if err != nil {
		return Session{}, fmt.Errorf("issue access token: %w", err)
	}
	return Session{
		UserID:           userID,
		AccessToken:      access,
		AccessTokenTTL:   s.cfg.AccessTokenTTL,
		RefreshToken:     refreshRaw,
		RefreshExpiresAt: refreshExpiresAt,
	}, nil
}

func verifyPassword(phc, password string) (bool, error) {
	parts := strings.Split(phc, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false, errors.New("unsupported password hash format")
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return false, fmt.Errorf("unsupported argon2 version %q", parts[2])
	}

	var memory, iterations uint32
	var parallelism uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &parallelism); err != nil {
		return false, fmt.Errorf("parse argon2 params: %w", err)
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, fmt.Errorf("decode salt: %w", err)
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, fmt.Errorf("decode key: %w", err)
	}

	got := argon2.IDKey([]byte(password), salt, iterations, memory, parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// sanitizeUserAgent makes the header safe to store: valid UTF-8 (Postgres
// rejects invalid text) and bounded length (headers can be large).
func sanitizeUserAgent(ua string) string {
	if len(ua) > maxUserAgentLen {
		ua = ua[:maxUserAgentLen]
	}
	return strings.ToValidUTF8(ua, "")
}

func earliest(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}
