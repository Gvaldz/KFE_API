package entities

type ProductReportItem struct {
	ProductID int32
	Name      string
	Category  string
	ImageURL  string
	Units     int32
	Revenue   float64
}

func NewProductReportItem(productID int32, name, category, imageURL string, units int32, revenue float64) *ProductReportItem {
	return &ProductReportItem{
		ProductID: productID,
		Name:      name,
		Category:  category,
		ImageURL:  imageURL,
		Units:     units,
		Revenue:   revenue,
	}
}