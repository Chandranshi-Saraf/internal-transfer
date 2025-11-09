package repository

import (
	"database/sql"
	"time"

	"internal-transfers/domain"
)

type DBExecutor interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

type AccountRepository struct {
	db DBExecutor
}

func NewAccountRepository(db DBExecutor) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) FindByID(id domain.AccountID) (*domain.Account, error) {
	var balanceStr string
	var createdAt, updatedAt time.Time

	err := r.db.QueryRow(
		"SELECT balance, created_at, updated_at FROM accounts WHERE account_id = $1",
		id.Int64(),
	).Scan(&balanceStr, &createdAt, &updatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrAccountNotFound
		}
		return nil, err
	}

	balance, err := domain.ValidateAmount(balanceStr)
	if err != nil || balance == nil {
		return nil, err
	}

	return &domain.Account{
		ID:        id,
		Balance:   *balance,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (r *AccountRepository) FindByIDForUpdate(id domain.AccountID) (*domain.Account, error) {
	var balanceStr string
	var createdAt, updatedAt time.Time

	err := r.db.QueryRow(
		"SELECT balance, created_at, updated_at FROM accounts WHERE account_id = $1 FOR UPDATE",
		id.Int64(),
	).Scan(&balanceStr, &createdAt, &updatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrAccountNotFound
		}
		return nil, err
	}

	balance, err := domain.ValidateAmount(balanceStr)
	if err != nil || balance == nil {
		return nil, err
	}

	return &domain.Account{
		ID:        id,
		Balance:   *balance,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}, nil
}

func (r *AccountRepository) Create(account *domain.Account) error {
	_, err := r.db.Exec(
		"INSERT INTO accounts (account_id, balance, created_at, updated_at) VALUES ($1, $2, $3, $4)",
		account.ID.Int64(),
		account.Balance.String(),
		account.CreatedAt,
		account.UpdatedAt,
	)

	if err != nil {
		// Check for duplicate key error
		if isDuplicateKeyError(err) {
			return domain.ErrAccountAlreadyExists
		}
		return err
	}

	return nil
}

func (r *AccountRepository) Update(account *domain.Account) error {
	_, err := r.db.Exec(
		"UPDATE accounts SET balance = $1, updated_at = $2 WHERE account_id = $3",
		account.Balance.String(),
		account.UpdatedAt,
		account.ID.Int64(),
	)

	if err != nil {
		return err
	}

	return nil
}

func (r *AccountRepository) Exists(id domain.AccountID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(
		"SELECT EXISTS(SELECT 1 FROM accounts WHERE account_id = $1)",
		id.Int64(),
	).Scan(&exists)

	if err != nil {
		return false, err
	}

	return exists, nil
}

func isDuplicateKeyError(err error) bool {
	// PostgreSQL error code 23505 is unique_violation
	return err != nil && (err.Error() == "pq: duplicate key value violates unique constraint \"accounts_pkey\"" ||
		err.Error() == "pq: duplicate key value violates unique constraint")
}
