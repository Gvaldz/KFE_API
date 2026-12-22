package repositories

import "kfe/src/internal/products/domain/entities"

type IProduct interface {
	Save(product entities.Product) error
	GetAll() ([]entities.Product, error)
	GetByID(id int32) (entities.Product, error)
	Update(product entities.Product) error
	Delete(id int32) error
	GetByCategory(categoryID int32) ([]entities.Product, error)
}
