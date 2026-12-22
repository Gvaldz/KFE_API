package controllers

import (
	"kfe/src/internal/sales/application"
	"kfe/src/internal/sales/domain/entities"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CreateSaleController struct {
	createSale *application.CreateSaleUseCase
}

func NewCreateSaleController(create *application.CreateSaleUseCase) *CreateSaleController {
	return &CreateSaleController{createSale: create}
}

func (ctrl *CreateSaleController) Create(c *gin.Context) {
	var req struct {
		Items []entities.CreateSaleItem `json:"items"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	sale, err := ctrl.createSale.Execute(req.Items)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Venta registrada correctamente", "sale": sale})
}
