package controllers

import (
	"kfe/src/internal/products/application"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type GetProductByCategoryController struct {
	getProductByCategory *application.GetProductByCategoryUseCase
}

func NewGetProductByCategoryController(getByCategory *application.GetProductByCategoryUseCase) *GetProductByCategoryController {
	return &GetProductByCategoryController{getProductByCategory: getByCategory}
}

func (ctrl *GetProductByCategoryController) GetByCategory(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	products, err := ctrl.getProductByCategory.Execute(int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, products)
}
