package idempotency

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	TTL   = 24 * time.Hour
	lease = time.Minute
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) claim(ctx context.Context, k Key) (Response, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Response{}, fmt.Errorf("claim key: %w", err)
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		INSERT INTO idempotency_keys (scope, key, fingerprint, expires_at)
		VALUES ($1, $2, $3, now() + $4::interval)
		ON CONFLICT (scope, key) DO NOTHING`,
		k.Scope, k.Value, k.Fingerprint, TTL)
	if err != nil {
		return Response{}, fmt.Errorf("claim key: %w", err)
	}
	if tag.RowsAffected() == 0 {
		if resp, err := s.existing(ctx, tx, k); resp.Replayed || err != nil {
			return resp, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Response{}, fmt.Errorf("claim key: %w", err)
	}
	return Response{}, nil
}

func (s *Store) existing(ctx context.Context, tx pgx.Tx, k Key) (Response, error) {
	var (
		fingerprint, body []byte
		status            string
		code              *int
		abandoned         bool
	)
	err := tx.QueryRow(ctx, `
	SELECT `)
}
