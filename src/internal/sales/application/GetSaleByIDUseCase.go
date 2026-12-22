package application

import (
	"kfe/src/internal/sales/domain/repositories"
	"kfe/src/internal/sales/domain/entities"
)

type GetSaleByIDUseCase struct {
	repo repositories.ISale
}

func NewGetSaleByIDUseCase(repo repositories.ISale) *GetSaleByIDUseCase {
	return &GetSaleByIDUseCase{repo: repo}
}

func (g *GetSaleByIDUseCase) Execute(id int32) (entities.Sale, error) {
	return g.repo.GetByID(id)
}
