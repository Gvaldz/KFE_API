package application

import (
	"kfe/src/internal/products/domain/repositories"
	"kfe/src/internal/products/domain/entities"
)

type CreateProductUseCase struct {
	repo repositories.IProduct
}

func NewCreateProductUseCase(repo repositories.IProduct) *CreateProductUseCase {
	return &CreateProductUseCase{repo: repo}
}

func (c *CreateProductUseCase) Execute(product entities.Product) error {
	return c.repo.Save(product)
}
