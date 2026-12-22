package application

import (
	"kfe/src/internal/products/domain/repositories"
	"kfe/src/internal/products/domain/entities"
)

type GetProductByIDUseCase struct {
	repo repositories.IProduct
}

func NewGetProductByIDUseCase(repo repositories.IProduct) *GetProductByIDUseCase {
	return &GetProductByIDUseCase{repo: repo}
}

func (g *GetProductByIDUseCase) Execute(id int32) (entities.Product, error) {
	return g.repo.GetByID(id)
}
