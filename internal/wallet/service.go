package wallet

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jupitters/go-payments/internal/platform/apperr"
)

const SettlementAccount = "settlement"

const MaxAmount = 100_000_000

var ErrWalletNotFound = fmt.Errorf("wallet %w", apperr.ErrNotFound)

type Money struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type Service struct {
	store *Store
}

func NewService(store *Store) *Service {
	return &Service{store: store}
}

func (s *Service) WithTx(tx pgx.Tx) *Service {
	return &Service{store: s.store.WithTx(tx)}
}

var currencyCode = regexp.MustCompile(`^[A-Z]{3}$`)

func (s *Service) CreateWallet(ctx context.Context, ownerID, currency string) (Account, error) {
	var v apperr.ValidationError
	owner, err := uuid.Parse(ownerID)
	if err != nil || owner == uuid.Nil {
		v.Add("owner_id", "must be a UUID")
	}
	if !currencyCode.MatchString(currency) {
		v.Add("currency", "must be a three-letter ISO 4217 code, like USD")
	}
	if err := v.Err(); err != nil {
		return Account{}, err
	}

	_, err = s.store.SystemAccount(ctx, SettlementAccount, currency)
	if errors.Is(err, ErrAccountNotFound) {
		v.Add("currency", "unsupported currency")
		return Account{}, v.Err()
	}
	if err != nil {
		return Account{}, err
	}

	acc, err := s.store.CreateAccount(ctx, NewAccount{
		Kind:          KindWallet,
		OwnerID:       &owner,
		Name:          currency + " wallet",
		Currency:      currency,
		NormalBalance: Credit,
	})
	if errors.Is(err, ErrAccountExists) {
		return Account{}, fmt.Errorf("%w: owner alerady has a wallet in %s", apperr.ErrConflict, currency)
	}

	return acc, err
}

func (s *Service) Wallet(ctx context.Context, id uuid.UUID) (Account, error) {
	acc, err := s.store.Account(ctx, id)
	if errors.Is(err, ErrAccountNotFound) || (err == nil && acc.Kind != KindWallet) {
		return Account{}, ErrWalletNotFound
	}
	return acc, err
}

func (s *Service) Balance(ctx context.Context, id uuid.UUID) (AccountBalance, error) {
	if _, err := s.Wallet(ctx, id); err != nil {
		return AccountBalance{}, err
	}
	return s.store.Balance(ctx, id)
}

func (s *Service) Deposit(ctx context.Context, walletID uuid.UUID, amount Money) (Transaction, error) {
	var v apperr.ValidationError

	checkAmount(&v, amount.Amount)

	w, err := s.Wallet(ctx, walletID)
	if err != nil {
		return Transaction{}, err
	}

	if amount.Currency != w.Currency {
		v.Add("currency", "must match the wallet's currency "+w.Currency)
	}
	if err := v.Err(); err != nil {
		return Transaction{}, err
	}

	settlement, err := s.store.SystemAccount(ctx, SettlementAccount, w.Currency)
	if err != nil {
		return Transaction{}, fmt.Errorf("settlement account for %s: %v", w.Currency, err)
	}

	return s.store.PostTransaction(ctx, NewTransaction{
		Description: "deposit",
		Postings: []Posting{
			{AccountID: settlement.ID, Direction: Debit, Amount: amount.Amount, Currency: w.Currency},
			{AccountID: w.ID, Direction: Credit, Amount: amount.Amount, Currency: w.Currency},
		},
	})
}

func checkAmount(v *apperr.ValidationError, amount int64) {
	switch {
	case amount <= 0:
		v.Add("amount", "must be a positive number of units, like 1050 for 10.50")
	case amount > MaxAmount:
		v.Add("amount", fmt.Sprintf("must be at most %d", MaxAmount))
	}
}

type Transfer struct {
	TransactionID uuid.UUID
	From, To      uuid.UUID
	Amount        Money
	CreatedAt     time.Time
}

func (s *Service) Transfer(ctx context.Context, fromID, toID string, amount Money) (Transfer, error) {
	var v apperr.ValidationError
	checkAmount(&v, amount.Amount)

	from, err := s.walletField(ctx, &v, "from", fromID)
	if err != nil {
		return Transfer{}, err
	}
	to, err := s.walletField(ctx, &v, "to", toID)
	if err != nil {
		return Transfer{}, err
	}

	if from.ID != uuid.Nil && to.ID != uuid.Nil {
		switch {
		case from.ID == to.ID:
			v.Add("to", "must be a different wallet")
		case to.Currency != from.Currency:
			v.Add("to", "must be a "+from.Currency+" wallet, like from")
		case amount.Currency != from.Currency:
			v.Add("currency", "must match the wallet's currency, "+from.Currency)
		}
	}
	if err := v.Err(); err != nil {
		return Transfer{}, err
	}

	tx, err := s.store.Transfer(ctx, from.ID, to.ID, amount.Amount, amount.Currency)
	if err != nil {
		return Transfer{}, err
	}

	return Transfer{
		TransactionID: tx.ID,
		From:          from.ID,
		To:            to.ID,
		Amount:        amount,
		CreatedAt:     tx.CreatedAt,
	}, nil
}

func (s *Service) walletField(ctx context.Context, v *apperr.ValidationError, field, id string) (Account, error) {
	wid, err := uuid.Parse(id)
	if err != nil {
		v.Add(field, "must be a wallet ID")
		return Account{}, nil
	}
	w, err := s.Wallet(ctx, wid)
	if errors.Is(err, ErrWalletNotFound) {
		v.Add(field, "no such wallet")
		return Account{}, nil
	}
	return w, err
}

const (
	DefaultPageSize = 20
	MaxPageSize     = 100
)

type EntryPage struct {
	Entries    []Entry
	NextCursor string
}

func (s *Service) Entries(ctx context.Context, walletID uuid.UUID, cursor string, limit int) (EntryPage, error) {
	var v apperr.ValidationError
	if limit < 1 || limit > MaxPageSize {
		v.Add("limit", fmt.Sprintf("must be between 1 and %d", MaxPageSize))
	}
	before, err := decodeCursor(cursor)
	if err != nil {
		v.Add("cursor", "invalid cursor")
	}
	if err := v.Err(); err != nil {
		return EntryPage{}, err
	}
	if _, err := s.Wallet(ctx, walletID); err != nil {
		return EntryPage{}, err
	}

	entries, err := s.store.Entries(ctx, walletID, before, int32(limit+1))
	if err != nil {
		return EntryPage{}, err
	}
	page := EntryPage{Entries: entries}
	if len(entries) > limit {
		page.Entries = entries[:limit]
		page.NextCursor = encodeCursor(entries[limit-1].ID)
	}
	return page, nil
}

func encodeCursor(id int64) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(id, 10)))
}

func decodeCursor(cursor string) (int64, error) {
	if cursor == "" {
		return 0, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return 0, nil
	}
	return strconv.ParseInt(string(b), 10, 64)
}
