// Package repository holds all PostgreSQL access.
package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DBTX is satisfied by both the connection pool and a transaction.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Store groups the repositories so a whole set can run inside one transaction.
type Store struct {
	begin        func(context.Context) (pgx.Tx, error)
	Users        *UserRepository
	Keys         *APIKeyRepository
	Sessions     *SessionRepository
	Buckets      *BucketRepository
	Permissions  *PermissionRepository
	FileShares   *ObjectPermissionRepository
	FolderShares *FolderPermissionRepository
	Folders      *FolderRepository
	Objects      *ObjectRepository
	ObjectList   *ObjectListRepository
	Metadata     *MetadataRepository
	Chunks       *ChunkRepository
	Workers      *WorkerRepository
	Replicas     *ReplicaRepository
	Health       *ReplicaHealthRepository
	Admin        *AdminRepository
}

// NewStore returns a store backed by the pool.
func NewStore(pool *pgxpool.Pool) *Store {
	store := newStore(pool)
	store.begin = pool.Begin
	return store
}

func newStore(db DBTX) *Store {
	return &Store{
		Users:        &UserRepository{db},
		Keys:         &APIKeyRepository{db},
		Sessions:     &SessionRepository{db},
		Buckets:      &BucketRepository{db},
		Permissions:  &PermissionRepository{db},
		FileShares:   &ObjectPermissionRepository{db},
		FolderShares: &FolderPermissionRepository{db},
		Folders:      &FolderRepository{db},
		Objects:      &ObjectRepository{db},
		ObjectList:   &ObjectListRepository{db},
		Metadata:     &MetadataRepository{db},
		Chunks:       &ChunkRepository{db},
		Workers:      &WorkerRepository{db},
		Replicas:     &ReplicaRepository{db},
		Health:       &ReplicaHealthRepository{db},
		Admin:        &AdminRepository{db},
	}
}

// WithTx runs fn in a transaction, committing if it returns nil (FR-S15).
// Calls nested inside an existing transaction join it.
func (s *Store) WithTx(ctx context.Context, fn func(tx *Store) error) error {
	if s.begin == nil {
		return fn(s)
	}
	tx, err := s.begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit
	if err := fn(newStore(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// IsUniqueViolation reports whether err is a duplicate-key error.
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// queryOne returns the single matching row, or nil if there is none.
func queryOne[T any](ctx context.Context, db DBTX, sql string, args ...any) (*T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	item, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[T])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func queryAll[T any](ctx context.Context, db DBTX, sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[T])
}

func queryValues[T any](ctx context.Context, db DBTX, sql string, args ...any) ([]T, error) {
	rows, err := db.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[T])
}

func queryValue[T any](ctx context.Context, db DBTX, sql string, args ...any) (T, error) {
	var value T
	err := db.QueryRow(ctx, sql, args...).Scan(&value)
	return value, err
}

func exec(ctx context.Context, db DBTX, sql string, args ...any) (int64, error) {
	tag, err := db.Exec(ctx, sql, args...)
	return tag.RowsAffected(), err
}
