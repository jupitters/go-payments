package wallet_test

import (
	"os"
	"testing"

	"github.com/jupitters/go-payments/internal/platform/postgres"
	"github.com/jupitters/go-payments/internal/wallet"
)

func newStore(t *testing.T) *wallet.Store {
	t.Helper()
	dsn := os.Getenv("WALLET_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WALLET_TEST_DATABASE_URL not set, skipping integration test")
	}
	pool, err := postgres.NewPool(t.Context(), dsn)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(pool.Close)
	return wallet.NewStore(pool)
}
