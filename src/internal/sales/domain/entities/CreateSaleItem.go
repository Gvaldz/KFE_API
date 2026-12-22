package entities

type CreateSaleItem struct {
	ProductID int32
	Quantity  int32
}

func NewCreateSaleItem(productID, quantity int32) *CreateSaleItem {
	return &CreateSaleItem{
		ProductID: productID,
		Quantity:  quantity,
	}
}