package controllers

import (
	"kfe/src/internal/products/application"
	"kfe/src/internal/products/domain/entities"
	"kfe/src/internal/products/infrastructure/helpers"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreateProductController struct {
	createProduct *application.CreateProductUseCase
}

func NewCreateProductController(create *application.CreateProductUseCase) *CreateProductController {
	return &CreateProductController{createProduct: create}
}

func (ctrl *CreateProductController) Create(c *gin.Context) {
	name := c.PostForm("name")
	description := c.PostForm("description")
	priceStr := c.PostForm("price")
	categoryIDStr := c.PostForm("category_id")

	if name == "" || priceStr == "" || categoryIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name, price y category_id son obligatorios"})
		return
	}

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

	var imageURL string
	file, err := c.FormFile("image")
	if err == nil {
		imageURL, err = helpers.SaveProductImage(c, file)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	product := entities.Product{
		Name:        name,
		Description: description,
		Price:       price,
		CategoryID:  int32(categoryID),
		ImageURL:    imageURL,
	}

	if err := ctrl.createProduct.Execute(product); err != nil {
		helpers.DeleteProductImage(imageURL)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Producto creado correctamente", "product": product})
}
