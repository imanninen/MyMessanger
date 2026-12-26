package storage

import (
	"context"

	"github.com/jackc/pgx/v5"

	"server/internal/platform/postgresx"
)

type Store struct {
	db postgresx.DBTX
}

func NewStore(db postgresx.DBTX) *Store {
	return &Store{db: db}
}

// InTx runs fn inside a transaction. The Store passed to fn is bound to that
// transaction. Returning an error from fn rolls back, nil commits.
// Calling InTx on a Store that is already in a transaction creates a savepoint.
func (s *Store) InTx(ctx context.Context, fn func(tx *Store) error) error {
	return pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		return fn(&Store{db: tx})
	})
}
