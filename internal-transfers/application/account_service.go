package application

import (
	"internal-transfers/domain"
	"internal-transfers/infrastructure/repository"
)

type AccountService struct {
	transaction func() repository.Txn
	accountRepo domain.AccountRepository
}

func NewAccountService(
	transaction func() repository.Txn,
	accountRepo domain.AccountRepository,
) *AccountService {
	return &AccountService{
		transaction: transaction,
		accountRepo: accountRepo,
	}
}

func (s *AccountService) CreateAccount(req CreateAccountRequest) error {
	accountID, err := domain.NewAccountID(req.AccountID)
	if err != nil {
		return err
	}

	initialBalance, err := domain.ValidateAmount(req.InitialBalance)
	if err != nil || initialBalance == nil {
		return err
	}

	account, err := domain.NewAccount(accountID, *initialBalance)
	if err != nil {
		return err
	}

	exists, err := s.accountRepo.Exists(accountID)
	if err != nil {
		return err
	}
	if exists {
		return domain.ErrAccountAlreadyExists
	}

	return s.accountRepo.Create(account)
}

func (s *AccountService) GetAccount(accountID int64) (*GetAccountResponse, error) {
	id, err := domain.NewAccountID(accountID)
	if err != nil {
		return nil, err
	}

	account, err := s.accountRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return &GetAccountResponse{
		AccountID: account.ID.Int64(),
		Balance:   account.Balance.String(),
	}, nil
}
