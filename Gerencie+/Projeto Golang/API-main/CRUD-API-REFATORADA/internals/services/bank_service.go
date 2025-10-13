package services

import (
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/models"
	"github.com/gustavolubacheski/API/CRUD-API-REFATORADA/internals/repositories"
)

type BankService struct {
	repo *repositories.BankRepository
}

func NewBankService(repo *repositories.BankRepository) *BankService {
	return &BankService{repo: repo}
}

func (s *BankService) GetAllBanks() ([]models.Bank, error) {
	return s.repo.GetAllBanks()
}
