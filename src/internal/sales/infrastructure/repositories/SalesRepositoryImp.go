package repositories

import (
	"database/sql"
	"fmt"
	"kfe/src/internal/sales/domain/entities"
)

type SaleRepo struct {
	db *sql.DB
}

func NewSaleRepo(db *sql.DB) *SaleRepo {
	return &SaleRepo{db: db}
}

func (r *SaleRepo) Create(items []entities.CreateSaleItem) (entities.Sale, error) {
	var sale entities.Sale

	tx, err := r.db.Begin()
	if err != nil {
		return sale, fmt.Errorf("error al iniciar transacción: %w", err)
	}
	defer tx.Rollback()

	var total float64
	var details []entities.SaleDetail

	for _, item := range items {
		var price float64
		var name string
		err := tx.QueryRow("SELECT name, price FROM products WHERE id = ?", item.ProductID).Scan(&name, &price)
		if err != nil {
			return sale, fmt.Errorf("producto con id %d no encontrado: %w", item.ProductID, err)
		}

		subtotal := price * float64(item.Quantity)
		total += subtotal

		details = append(details, entities.SaleDetail{
			ProductID:   item.ProductID,
			ProductName: name,
			Quantity:    item.Quantity,
			UnitPrice:   price,
			Subtotal:    subtotal,
		})
	}

	// 2. Insertar cabecera en sales
	res, err := tx.Exec("INSERT INTO sales (total) VALUES (?)", total)
	if err != nil {
		return sale, fmt.Errorf("error al registrar venta: %w", err)
	}
	saleID, err := res.LastInsertId()
	if err != nil {
		return sale, fmt.Errorf("error al obtener id de la venta: %w", err)
	}

	// 3. Insertar cada producto en sale_details
	for i := range details {
		details[i].SaleID = int32(saleID)
		resDetail, err := tx.Exec(
			"INSERT INTO sale_details (sale_id, product_id, quantity, unit_price) VALUES (?, ?, ?, ?)",
			saleID, details[i].ProductID, details[i].Quantity, details[i].UnitPrice,
		)
		if err != nil {
			return sale, fmt.Errorf("error al registrar detalle de venta: %w", err)
		}
		detailID, _ := resDetail.LastInsertId()
		details[i].ID = int32(detailID)
	}

	if err := tx.Commit(); err != nil {
		return sale, fmt.Errorf("error al confirmar venta: %w", err)
	}

	sale.ID = int32(saleID)
	sale.Total = total
	sale.Details = details
	return sale, nil
}