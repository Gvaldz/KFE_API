package infrastructure

import (
	"database/sql"
	"fmt"
	"kfe/src/internal/products/domain/entities"
)

type ProductRepositoryImpl struct {
	db *sql.DB
}

func NewProductRepositoryImpl(db *sql.DB) *ProductRepositoryImpl {
	return &ProductRepositoryImpl{db: db}
}

func (r *ProductRepositoryImpl) Save(product entities.Product) error {
	query := "INSERT INTO products (category_id, name, description, price, image_url) VALUES (?, ?, ?, ?, ?)"
	_, err := r.db.Exec(query, product.CategoryID, product.Name, product.Description, product.Price, product.ImageURL)
	if err != nil {
		return fmt.Errorf("error al guardar producto: %w", err)
	}
	return nil
}

func (r *ProductRepositoryImpl) Update(product entities.Product) error {
	query := "UPDATE products SET category_id=?, name=?, description=?, price=?, image_url=? WHERE id = ?"
	result, err := r.db.Exec(query, product.CategoryID, product.Name, product.Description, product.Price, product.ImageURL, product.ID)
	if err != nil {
		return fmt.Errorf("error al actualizar producto: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("producto no encontrado")
	}
	return nil
}

func (r *ProductRepositoryImpl) GetAll() ([]entities.Product, error) {
	query := "SELECT id, category_id, name, description, price, COALESCE(image_url, ''), created_at FROM products"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener productos: %w", err)
	}
	defer rows.Close()

	var products []entities.Product
	for rows.Next() {
		var p entities.Product
		if err := rows.Scan(&p.ID, &p.CategoryID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("error al escanear producto: %w", err)
		}
		products = append(products, p)
	}
	return products, nil
}

func (r *ProductRepositoryImpl) GetByID(id int32) (entities.Product, error) {
	var p entities.Product
	query := "SELECT id, category_id, name, description, price, COALESCE(image_url, ''), created_at FROM products WHERE id = ?"
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.CategoryID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.CreatedAt)
	if err != nil {
		return p, fmt.Errorf("producto no encontrado: %w", err)
	}
	return p, nil
}

func (r *ProductRepositoryImpl) GetByCategory(id int32) ([]entities.Product, error) {
	query := "SELECT id, category_id, name, description, price, COALESCE(image_url, ''), created_at FROM products WHERE category_id = ?"
	rows, err := r.db.Query(query, id)
	if err != nil {
		return nil, fmt.Errorf("error al obtener productos: %w", err)
	}
	defer rows.Close()

	var products []entities.Product
	for rows.Next() {
		var p entities.Product
		if err := rows.Scan(&p.ID, &p.CategoryID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("error al escanear producto: %w", err)
		}
		products = append(products, p)
	}
	return products, nil
}


func (r *ProductRepositoryImpl) Delete(id int32) error {
	query := "DELETE FROM products WHERE id = ?"
	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("error al eliminar producto: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("producto no encontrado")
	}
	return nil
}
