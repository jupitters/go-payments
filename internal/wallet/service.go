package wallet

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/google/uuid"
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
