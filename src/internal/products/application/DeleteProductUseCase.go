package application

import (
	"kfe/src/internal/products/domain/repositories"
)

type DeleteProductUseCase struct {
	repo repositories.IProduct
}

func NewDeleteProductUseCase(repo repositories.IProduct) *DeleteProductUseCase {
	return &DeleteProductUseCase{repo: repo}
}

func (d *DeleteProductUseCase) Execute(id int32) error {
	return d.repo.Delete(id)
}
