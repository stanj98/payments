// Package wallet is the wallet service: accounts, balances and the ledger.
package wallet

import (
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stanj98/payments/internal/wallet/walletdb"
)

// The generated models double as our domain types for now. The aliases mean
// callers only ever import package wallet, never walletdb
type (
	Account        = walletdb.Account
	AccountBalance = walletdb.AccountBalance
	Entry          = walletdb.Entry
	NewAccount     = walletdb.CreateAccountParams
	Direction      = walletdb.EntryDirection
)

const (
	Debit  = walletdb.EntryDirectionDebit
	Credit = walletdb.EntryDirectionCredit
)

// ErrAccountNotFound is returned when an account does not exist.
var ErrAccountNotFound = errors.New("wallet: account not found")

// Store is the wallet's data access layer, often called a repository. It wraps
// the sqlc queries, and owns database transactions
type Store struct {
	pool *pgxpool.Pool
	q    *walletdb.Queries
}

// NewStore returns a Store that runs its queries on pool
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool, q: walletdb.New(pool)}
}
