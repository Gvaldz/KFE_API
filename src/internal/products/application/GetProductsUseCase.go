package application

import (
	"kfe/src/internal/products/domain/repositories"
	"kfe/src/internal/products/domain/entities"
)

type GetAllProductsUseCase struct {
	repo repositories.IProduct
}

func NewGetAllProductsUseCase(repo repositories.IProduct) *GetAllProductsUseCase {
	return &GetAllProductsUseCase{repo: repo}
}

func (g *GetAllProductsUseCase) Execute() ([]entities.Product, error) {
	return g.repo.GetAll()
}
