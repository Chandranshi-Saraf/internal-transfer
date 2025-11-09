package domain

import "errors"

// Domain errors
var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account already exists")
	ErrInsufficientBalance  = errors.New("insufficient balance")
	ErrInvalidAmount        = errors.New("invalid amount")
	ErrInvalidAccountID     = errors.New("invalid account_id")
	ErrSameAccountTransfer  = errors.New("source and destination accounts cannot be the same")
	ErrInvalidMoney         = errors.New("invalid money value")
)


