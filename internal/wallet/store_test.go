package wallet_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stanj98/payments/internal/platform/postgres"
	"github.com/stanj98/payments/internal/wallet"
)

//newStore connects to the database in WALLET_TEST_DATABASE_URL. Without it the
//test is skipped, so go test ./... still passes on a machine without Docker.

func newStore(t *testing.T) *wallet.Store {
	t.Helper()
	dsn := os.GetEnv("WALLET_TEST_DATABASE_URL")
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

// newAccount opens a fresh USD account, so every test works on its own data.
func newAccount(t *testing.T, s *wallet.Store, name string, side wallet.Direction) uuid.UUID {
	t.Helper()
	acc, err := s.CreateAccount(t.Context(), wallet.NewAccount{
		Name:     name,
		Currency: "USD",
	})
	if err != nil {
		t.Fatalf("create account %s: %v", name, err)
	}
	return acc.ID
}

// balance returns an account's current balance in cents
func balance(t *testing.T, s *wallet.Store, id uuid.UUID) int64 {
	t.Helper()
	b, err := s.Balance(t.Context(), id)
	if err != nil {
		t.Fatalf("balance: %v", err)
	}
	return b.Balance
}
