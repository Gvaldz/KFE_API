package application

import (
	"kfe/src/internal/products/domain/repositories"
	"kfe/src/internal/products/domain/entities"
)

type UpdateProductUseCase struct {
	repo repositories.IProduct
}

func NewUpdateProductUseCase(repo repositories.IProduct) *UpdateProductUseCase {
	return &UpdateProductUseCase{repo: repo}
}

func (u *UpdateProductUseCase) Execute(product entities.Product) error {
	return u.repo.Update(product)
}
