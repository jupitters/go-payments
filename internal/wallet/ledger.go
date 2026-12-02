package wallet

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jupitters/go-payments/internal/wallet/walletdb"
)

type Posting struct {
	AccountID uuid.UUID
	Direction Direction
	Amount    int64
	Currency  string
}

type NewTransaction struct {
	Description string
	Postings    []Posting
}

type Transaction struct {
	walletdb.Transaction
	Entries []Entry `json:"entries"`
}

func (s *Store) inTx(ctx context.Context, fn func(q *walletdb.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}

	defer tx.Rollback(ctx)

	if err := fn(s.q.WithTx(tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}
