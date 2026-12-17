package wallet_test

import (
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jupitters/go-payments/internal/wallet"
)

func usd(cents int64) wallet.Money {
	return wallet.Money{Amount: cents, Currency: "USD"}
}

func newWallet(t *testing.T, svc *wallet.Service, amount int64) uuid.UUID {
	t.Helper()
	w, err := svc.CreateWallet(t.Context(), uuid.NewString(), "USD")
	if err != nil {
		t.Fatalf("create wallet: %v", err)
	}
	if amount > 0 {
		if _, err := svc.Deposit(t.Context(), w.ID, usd(amount)); err != nil {
			t.Fatalf("depoist: %v", err)
		}
	}
	return w.ID
}

func concurrently(n int, fn func() error) []error {
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup

	for i := range n {
		wg.Go(func() {
			<-start
			errs[i] = fn()
		})
	}
	close(start)
	wg.Wait()
	return errs
}
