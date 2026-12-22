package repositories

import "kfe/src/internal/sales/domain/entities"

type ISale interface {
	Create(items []entities.CreateSaleItem) (entities.Sale, error)
	GetAll() ([]entities.Sale, error)
	GetByID(id int32) (entities.Sale, error)
}
