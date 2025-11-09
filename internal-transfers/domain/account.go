package domain

import (
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

type AccountID int64

func NewAccountID(id int64) (AccountID, error) {
	if id <= 0 {
		return 0, ErrInvalidAccountID
	}
	return AccountID(id), nil
}

func (id AccountID) Int64() int64 {
	return int64(id)
}

func (id AccountID) String() string {
	return fmt.Sprintf("%d", int64(id))
}

type Account struct {
	ID        AccountID
	Balance   decimal.Decimal
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewAccount(id AccountID, initialBalance decimal.Decimal) (*Account, error) {
	return &Account{
		ID:        id,
		Balance:   initialBalance,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func (a *Account) Credit(amount decimal.Decimal) {
	a.Balance = a.Balance.Add(amount)
	a.UpdatedAt = time.Now()
}

func (a *Account) Debit(amount decimal.Decimal) error {
	newBalance := a.Balance.Sub(amount)
	a.Balance = newBalance
	a.UpdatedAt = time.Now()
	return nil
}

func (a *Account) HasSufficientBalance(amount decimal.Decimal) bool {
	return a.Balance.GreaterThanOrEqual(amount)
}
