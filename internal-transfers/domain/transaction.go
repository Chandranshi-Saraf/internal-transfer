package domain

import (
	"fmt"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type TransactionStatus string

const (
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
)

type Transaction struct {
	ID                   int64
	SourceAccountID      AccountID
	DestinationAccountID AccountID
	Amount               decimal.Decimal
	Status               TransactionStatus
	CreatedAt            time.Time
}

func NewTransaction(
	id int64,
	sourceAccountID AccountID,
	destinationAccountID AccountID,
	amount decimal.Decimal,
) (*Transaction, error) {
	if sourceAccountID == destinationAccountID {
		return nil, ErrSameAccountTransfer
	}

	return &Transaction{
		ID:                   id,
		SourceAccountID:      sourceAccountID,
		DestinationAccountID: destinationAccountID,
		Amount:               amount,
		Status:               TransactionStatusCompleted,
		CreatedAt:            time.Now(),
	}, nil
}

func (t *Transaction) MarkAsFailed() {
	t.Status = TransactionStatusFailed
}

func ValidateAmount(value string) (*decimal.Decimal, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, ErrInvalidMoney
	}

	amount, err := decimal.NewFromString(value)
	if err != nil {
		return nil, err
	}

	if amount.IsNegative() || amount.IsZero() {
		return nil, fmt.Errorf("%w: amount cannot be negative", ErrInvalidAmount)
	}

	return &amount, nil
}
