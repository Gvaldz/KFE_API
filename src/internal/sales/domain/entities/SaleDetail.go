package entities

type SaleDetail struct {
	ID          int32
	SaleID      int32
	ProductID   int32
	ProductName string
	Quantity    int32
	UnitPrice   float64
	Subtotal    float64
}

func NewSaleDetail(id, saleID, productID int32, productName string, quantity int32, unitPrice, subtotal float64) *SaleDetail {
	return &SaleDetail{
		ID:          id,
		SaleID:      saleID,
		ProductID:   productID,
		ProductName: productName,
		Quantity:    quantity,
		UnitPrice:   unitPrice,
		Subtotal:    subtotal,
	}
}