package controllers

import (
	"kfe/src/internal/products/application"
	"kfe/src/internal/products/domain/entities"
	"kfe/src/internal/products/infrastructure/helpers"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UpdateProductController struct {
	updateProduct  *application.UpdateProductUseCase
	getProductByID *application.GetProductByIDUseCase
}

func NewUpdateProductController(
	update *application.UpdateProductUseCase,
	getByID *application.GetProductByIDUseCase,
) *UpdateProductController {
	return &UpdateProductController{
		updateProduct:  update,
		getProductByID: getByID,
	}
}

func (ctrl *UpdateProductController) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	existing, err := ctrl.getProductByID.Execute(int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Producto no encontrado"})
		return
	}

	name := c.PostForm("name")
	description := c.PostForm("description")
	priceStr := c.PostForm("price")
	categoryIDStr := c.PostForm("category_id")

	price, err := strconv.ParseFloat(priceStr, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "price debe ser un número válido"})
		return
	}

	categoryID, err := strconv.Atoi(categoryIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "category_id debe ser un entero válido"})
		return
	}

	imageURL := existing.ImageURL
	oldImageURL := ""

	file, err := c.FormFile("image")
	if err == nil {
		newURL, err := helpers.SaveProductImage(c, file)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		oldImageURL = existing.ImageURL
		imageURL = newURL
	}

	product := entities.Product{
		ID:          int32(id),
		Name:        name,
		Description: description,
		Price:       price,
		CategoryID:  int32(categoryID),
		ImageURL:    imageURL,
	}

	if err := ctrl.updateProduct.Execute(product); err != nil {
		if oldImageURL != "" {
			helpers.DeleteProductImage(imageURL)
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if oldImageURL != "" {
		helpers.DeleteProductImage(oldImageURL)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Producto actualizado correctamente", "product": product})
}
