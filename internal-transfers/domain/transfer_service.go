package domain

import "github.com/shopspring/decimal"

type TransferService struct {
	accountRepo     AccountRepository
	transactionRepo TransactionRepository
}

func NewTransferService(
	accountRepo AccountRepository,
	transactionRepo TransactionRepository,
) *TransferService {
	return &TransferService{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
	}
}

func (s *TransferService) Transfer(
	sourceAccountID AccountID,
	destinationAccountID AccountID,
	amount decimal.Decimal,
) error {
	if sourceAccountID == destinationAccountID {
		return ErrSameAccountTransfer
	}

	sourceAccount, err := s.accountRepo.FindByIDForUpdate(sourceAccountID)
	if err != nil {
		return err
	}

	destinationAccount, err := s.accountRepo.FindByIDForUpdate(destinationAccountID)
	if err != nil {
		return err
	}

	if !sourceAccount.HasSufficientBalance(amount) {
		return ErrInsufficientBalance
	}

	if err := sourceAccount.Debit(amount); err != nil {
		return err
	}
	destinationAccount.Credit(amount)

	if err := s.accountRepo.Update(sourceAccount); err != nil {
		return err
	}
	if err := s.accountRepo.Update(destinationAccount); err != nil {
		return err
	}

	transaction, err := NewTransaction(0, sourceAccountID, destinationAccountID, amount)
	if err != nil {
		return err
	}

	if err := s.transactionRepo.Create(transaction); err != nil {
		return err
	}

	return nil
}
