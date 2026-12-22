package application

import (
	"kfe/src/internal/sales/domain/repositories"
	"kfe/src/internal/sales/domain/entities"
)

type GetAllSalesUseCase struct {
	repo repositories.ISale
}

func NewGetAllSalesUseCase(repo repositories.ISale) *GetAllSalesUseCase {
	return &GetAllSalesUseCase{repo: repo}
}

func (g *GetAllSalesUseCase) Execute() ([]entities.Sale, error) {
	return g.repo.GetAll()
}
