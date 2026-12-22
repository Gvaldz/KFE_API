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

	res, err := tx.Exec("INSERT INTO sales (total) VALUES (?)", total)
	if err != nil {
		return sale, fmt.Errorf("error al registrar venta: %w", err)
	}
	saleID, err := res.LastInsertId()
	if err != nil {
		return sale, fmt.Errorf("error al obtener id de la venta: %w", err)
	}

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


func (r *SaleRepo) GetAll() ([]entities.Sale, error) {
	query := "SELECT id, sale_date, total FROM sales ORDER BY sale_date DESC"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error al obtener ventas: %w", err)
	}
	defer rows.Close()

	var sales []entities.Sale
	for rows.Next() {
		var s entities.Sale
		if err := rows.Scan(&s.ID, &s.SaleDate, &s.Total); err != nil {
			return nil, fmt.Errorf("error al escanear venta: %w", err)
		}
		sales = append(sales, s)
	}
	return sales, nil
}

func (r *SaleRepo) GetByID(id int32) (entities.Sale, error) {
	var s entities.Sale
	err := r.db.QueryRow("SELECT id, sale_date, total FROM sales WHERE id = ?", id).
		Scan(&s.ID, &s.SaleDate, &s.Total)
	if err != nil {
		return s, fmt.Errorf("venta no encontrada: %w", err)
	}

	queryDetails := `
		SELECT sd.id, sd.sale_id, sd.product_id, p.name, sd.quantity, sd.unit_price, sd.subtotal
		FROM sale_details sd
		INNER JOIN products p ON sd.product_id = p.id
		WHERE sd.sale_id = ?
	`
	rows, err := r.db.Query(queryDetails, id)
	if err != nil {
		return s, fmt.Errorf("error al obtener detalles de la venta: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var d entities.SaleDetail
		if err := rows.Scan(&d.ID, &d.SaleID, &d.ProductID, &d.ProductName, &d.Quantity, &d.UnitPrice, &d.Subtotal); err != nil {
			return s, fmt.Errorf("error al escanear detalle: %w", err)
		}
		s.Details = append(s.Details, d)
	}

	return s, nil
}