package entities
type Sale struct {
	ID       int32
	SaleDate string
	Total    float64
	Details  []SaleDetail
}

func NewSale(id int32, saleDate string, total float64, details []SaleDetail) *Sale {
	return &Sale{
		ID:       id,
		SaleDate: saleDate,
		Total:    total,
		Details:  details,
	}
}