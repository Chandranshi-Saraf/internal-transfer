package repository

import (
	"internal-transfers/domain"
)

type TransactionRepository struct {
	db DBExecutor
}

func NewTransactionRepository(db DBExecutor) *TransactionRepository {
	return &TransactionRepository{db: db}
}

func (r *TransactionRepository) Create(transaction *domain.Transaction) error {
	_, err := r.db.Exec(
		"INSERT INTO transactions (source_account_id, destination_account_id, amount, status, created_at) VALUES ($1, $2, $3, $4, $5)",
		transaction.SourceAccountID.Int64(),
		transaction.DestinationAccountID.Int64(),
		transaction.Amount.String(),
		string(transaction.Status),
		transaction.CreatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}
