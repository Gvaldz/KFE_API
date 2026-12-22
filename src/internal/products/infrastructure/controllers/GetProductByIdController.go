package controllers

import (
	"kfe/src/internal/products/application"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type GetProductByIDController struct {
	getProductByID *application.GetProductByIDUseCase
}

func NewGetProductByIDController(getByID *application.GetProductByIDUseCase) *GetProductByIDController {
	return &GetProductByIDController{getProductByID: getByID}
}

func (ctrl *GetProductByIDController) GetByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	product, err := ctrl.getProductByID.Execute(int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, product)
}
