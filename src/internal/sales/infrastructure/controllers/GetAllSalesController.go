package controllers

import (
	"kfe/src/internal/sales/application"
	"net/http"

	"github.com/gin-gonic/gin"
)

type GetAllSalesController struct {
	getAllSales *application.GetAllSalesUseCase
}

func NewGetAllSalesController(getAll *application.GetAllSalesUseCase) *GetAllSalesController {
	return &GetAllSalesController{getAllSales: getAll}
}

func (ctrl *GetAllSalesController) GetAll(c *gin.Context) {
	sales, err := ctrl.getAllSales.Execute()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sales)
}
