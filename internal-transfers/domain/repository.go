package domain

type AccountRepository interface {
	FindByID(id AccountID) (*Account, error)
	FindByIDForUpdate(id AccountID) (*Account, error)
	Create(account *Account) error
	Update(account *Account) error
	Exists(id AccountID) (bool, error)
}

type TransactionRepository interface {
	Create(transaction *Transaction) error
}
