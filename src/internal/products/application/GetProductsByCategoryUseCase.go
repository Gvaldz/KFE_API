package application

import (
	"kfe/src/internal/products/domain/repositories"
	"kfe/src/internal/products/domain/entities"
)

type GetProductByCategoryUseCase struct {
	repo repositories.IProduct
}

func NewGetProductByCategoryUseCase(repo repositories.IProduct) *GetProductByCategoryUseCase {
	return &GetProductByCategoryUseCase{repo: repo}
}

func (g *GetProductByCategoryUseCase) Execute(id int32) ([]entities.Product, error) {
	return g.repo.GetByCategory(id)
}
