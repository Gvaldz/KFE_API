package application

import (
	"fmt"
	"kfe/src/internal/sales/domain/repositories"
	"kfe/src/internal/sales/domain/entities"
)

type CreateSaleUseCase struct {
	repo repositories.ISale
}

func NewCreateSaleUseCase(repo repositories.ISale) *CreateSaleUseCase {
	return &CreateSaleUseCase{repo: repo}
}

func (c *CreateSaleUseCase) Execute(items []entities.CreateSaleItem) (entities.Sale, error) {
	if len(items) == 0 {
		return entities.Sale{}, fmt.Errorf("la venta debe contener al menos un producto")
	}
	for _, item := range items {
		if item.Quantity <= 0 {
			return entities.Sale{}, fmt.Errorf("la cantidad debe ser mayor a 0")
		}
	}
	return c.repo.Create(items)
}
