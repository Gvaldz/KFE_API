package entities

type Product struct {
	ID          int32
	Name        string
	Description string
	Price       float64
	CategoryID  int32
	ImageURL    string
	CreatedAt   string
}

func NewProduct(id int32, name, description string, price float64, categoryID int32, imageURL, createdAt string) *Product {
	return &Product{
		ID:          id,
		Name:        name,
		Description: description,
		Price:       price,
		CategoryID:  categoryID,
		ImageURL:    imageURL,
		CreatedAt:   createdAt,
	}
}
