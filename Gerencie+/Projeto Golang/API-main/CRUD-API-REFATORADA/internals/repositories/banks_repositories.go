package repositories

import (
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/models"
)

type BankRepository struct {
	banks []models.Bank
}

func NewBankRepository() *BankRepository {
	return &BankRepository{
		banks: models.GetBrazilianBanks(),
	}
}

func (r *BankRepository) GetAllBanks() ([]models.Bank, error) {
	return r.banks, nil
}
