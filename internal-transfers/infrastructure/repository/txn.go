package repository

import (
	"database/sql"

	"internal-transfers/domain"
)

type Txn interface {
	Begin() error
	Commit() error
	Rollback() error
	AccountRepository() domain.AccountRepository
	TransactionRepository() domain.TransactionRepository
	TransferService() *domain.TransferService
}

type txn struct {
	db              *sql.DB
	tx              *sql.Tx
	accountRepo     *AccountRepository
	transactionRepo *TransactionRepository
	transferService *domain.TransferService
}

func NewTxn(db *sql.DB) Txn {
	return &txn{
		db: db,
	}
}

func (u *txn) Begin() error {
	tx, err := u.db.Begin()
	if err != nil {
		return err
	}

	u.tx = tx

	u.accountRepo = NewAccountRepository(tx)
	u.transactionRepo = NewTransactionRepository(tx)
	u.transferService = domain.NewTransferService(u.accountRepo, u.transactionRepo)

	return nil
}

func (u *txn) Commit() error {
	if u.tx == nil {
		return nil
	}
	return u.tx.Commit()
}

func (u *txn) Rollback() error {
	if u.tx == nil {
		return nil
	}
	return u.tx.Rollback()
}

func (u *txn) AccountRepository() domain.AccountRepository {
	return u.accountRepo
}

func (u *txn) TransactionRepository() domain.TransactionRepository {
	return u.transactionRepo
}

func (u *txn) TransferService() *domain.TransferService {
	return u.transferService
}
