package controllers

import (
	"kfe/src/internal/products/application"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GetAllProductsController struct {
	getAllProducts *application.GetAllProductsUseCase
}

func NewGetAllProductsController(getAll *application.GetAllProductsUseCase) *GetAllProductsController {
	return &GetAllProductsController{getAllProducts: getAll}
}

func (ctrl *GetAllProductsController) GetAll(c *gin.Context) {
	products, err := ctrl.getAllProducts.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, products)
}
