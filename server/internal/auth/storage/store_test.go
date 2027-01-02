package storage

import (
	"context"
	"crypto/sha256"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"server/internal/platform/postgresx"
)

// Integration tests against a real, migrated auth database.
// Run: AUTH_TEST_DATABASE_URL=postgres://... go test ./internal/auth/storage/ (or `make test-auth-store`).
// Every test runs in a transaction that is rolled back, so no data is left behind.

var testPool *pgxpool.Pool

func TestMain(m *testing.M) {
	url := os.Getenv("AUTH_TEST_DATABASE_URL")
	if url != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		pool, err := postgresx.NewPool(ctx, url)
		cancel()
		if err != nil {
			panic(err)
		}
		testPool = pool
	}
	code := m.Run()
	if testPool != nil {
		testPool.Close()
	}
	os.Exit(code)
}

func TestCreateAndGetUser(t *testing.T) {
	s, ctx := txStore(t), context.Background()

	created, err := s.CreateUser(ctx, "Store_Test_User", "hash1")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.CreatedAt.IsZero() {
		t.Fatalf("db-generated fields not returned: %+v", created)
	}

	got, err := s.GetUserByUsername(ctx, "Store_Test_User")
	if err != nil {
		t.Fatal(err)
	}
	if got != created {
		t.Fatalf("got %+v, want %+v", got, created)
	}

	// case-sensitive: "store_test_user" is a different, non-existent user
	if _, err := s.GetUserByUsername(ctx, "store_test_user"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

// Each failing insert aborts the surrounding transaction, so these run in separate tests.

func TestCreateUserDuplicate(t *testing.T) {
	s, ctx := txStore(t), context.Background()
	if _, err := s.CreateUser(ctx, "dup_user", "h"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateUser(ctx, "dup_user", "h"); !errors.Is(err, ErrUsernameTaken) {
		t.Fatalf("want ErrUsernameTaken, got %v", err)
	}
}

func TestCreateUserInvalidUsername(t *testing.T) {
	s, ctx := txStore(t), context.Background()
	if _, err := s.CreateUser(ctx, "ab", "h"); !errors.Is(err, ErrInvalidUsername) {
		t.Fatalf("want ErrInvalidUsername, got %v", err)
	}
}

func TestRefreshTokenRotation(t *testing.T) {
	s, ctx := txStore(t), context.Background()

	user, err := s.CreateUser(ctx, "token_user", "h")
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	family := uuid.Must(uuid.NewV7())
	hash1 := sha256.Sum256([]byte("token-1"))
	newToken := NewRefreshToken{
		UserID:           user.ID,
		FamilyID:         family,
		TokenHash:        hash1[:],
		ExpiresAt:        now.Add(30 * 24 * time.Hour),
		SessionExpiresAt: now.Add(90 * 24 * time.Hour),
		UserAgent:        "test-agent",
	}
	t1, err := s.CreateRefreshToken(ctx, newToken)
	if err != nil {
		t.Fatal(err)
	}
	if t1.ID == uuid.Nil || t1.RevokedAt != nil || t1.ReplacedBy != nil || t1.UserAgent != "test-agent" {
		t.Fatalf("unexpected token: %+v", t1)
	}

	// rotation inside a transaction, as the service will do it
	hash2 := sha256.Sum256([]byte("token-2"))
	var t2 RefreshToken
	err = s.InTx(ctx, func(tx *Store) error {
		old, err := tx.GetRefreshTokenByHashForUpdate(ctx, hash1[:])
		if err != nil {
			return err
		}
		next := newToken
		next.TokenHash = hash2[:]
		next.UserAgent = "" // stored as NULL
		if t2, err = tx.CreateRefreshToken(ctx, next); err != nil {
			return err
		}
		return tx.MarkRefreshTokenReplaced(ctx, old.ID, t2.ID)
	})
	if err != nil {
		t.Fatal(err)
	}

	old, err := s.GetRefreshTokenByHashForUpdate(ctx, hash1[:])
	if err != nil {
		t.Fatal(err)
	}
	if old.RevokedAt == nil || old.ReplacedBy == nil || *old.ReplacedBy != t2.ID {
		t.Fatalf("old token not marked replaced: %+v", old)
	}
	if t2.UserAgent != "" || t2.FamilyID != family {
		t.Fatalf("unexpected new token: %+v", t2)
	}

	// already revoked: second replace must fail
	if err := s.MarkRefreshTokenReplaced(ctx, old.ID, t2.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}

	// logout: only t2 is still active
	n, err := s.RevokeRefreshTokenFamily(ctx, family)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("revoked %d tokens, want 1", n)
	}

	missing := sha256.Sum256([]byte("nope"))
	if _, err := s.GetRefreshTokenByHashForUpdate(ctx, missing[:]); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestInTxRollback(t *testing.T) {
	s, ctx := txStore(t), context.Background()

	boom := errors.New("boom")
	err := s.InTx(ctx, func(tx *Store) error {
		if _, err := tx.CreateUser(ctx, "rolled_back", "h"); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("want boom, got %v", err)
	}
	if _, err := s.GetUserByUsername(ctx, "rolled_back"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("user survived rollback: %v", err)
	}
}

// txStore returns a Store bound to a transaction that is rolled back after the test.
func txStore(t *testing.T) *Store {
	t.Helper()
	if testPool == nil {
		t.Skip("AUTH_TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	tx, err := testPool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	return NewStore(tx)
}
