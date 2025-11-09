package application

import (
	"internal-transfers/domain"
	"internal-transfers/infrastructure/repository"
)

type TransactionService struct {
	transaction func() repository.Txn
}

func NewTransactionService(transaction func() repository.Txn) *TransactionService {
	return &TransactionService{
		transaction: transaction,
	}
}

func (s *TransactionService) ProcessTransaction(req CreateTransactionRequest) error {
	sourceAccountID, err := domain.NewAccountID(req.SourceAccountID)
	if err != nil {
		return err
	}

	destinationAccountID, err := domain.NewAccountID(req.DestinationAccountID)
	if err != nil {
		return err
	}

	amount, err := domain.ValidateAmount(req.Amount)
	if err != nil {
		return err
	}

	if sourceAccountID == destinationAccountID {
		return domain.ErrSameAccountTransfer
	}

	transaction := s.transaction()
	if err := transaction.Begin(); err != nil {
		return err
	}
	defer transaction.Rollback()

	transferService := transaction.TransferService()

	if err := transferService.Transfer(sourceAccountID, destinationAccountID, *amount); err != nil {
		return err
	}

	if err := transaction.Commit(); err != nil {
		return err
	}

	return nil
}
