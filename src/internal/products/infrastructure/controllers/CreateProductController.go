package controllers

import (
	"kfe/src/internal/products/application"
	"kfe/src/internal/products/domain/entities"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CreateProductController struct {
	createProduct *application.CreateProductUseCase
}

func NewCreateProductController(create *application.CreateProductUseCase) *CreateProductController {
	return &CreateProductController{createProduct: create}
}

func (ctrl *CreateProductController) Create(c *gin.Context) {
	var req struct {
		Name        string  `json:"name"`
		Description string  `json:"description"`
		Price       float64 `json:"price"`
		CategoryID  int32   `json:"category_id"`
		ImageURL    string  `json:"image_url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product := entities.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		CategoryID:  req.CategoryID,
		ImageURL:    req.ImageURL,
	}

	if err := ctrl.createProduct.Execute(product); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Producto creado correctamente", "product": product})
}
