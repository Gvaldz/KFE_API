package controllers

import (
	"kfe/src/internal/sales/application"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type GetSaleByIDController struct {
	getSaleByID *application.GetSaleByIDUseCase
}

func NewGetSaleByIDController(getByID *application.GetSaleByIDUseCase) *GetSaleByIDController {
	return &GetSaleByIDController{getSaleByID: getByID}
}

func (ctrl *GetSaleByIDController) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID inválido"})
		return
	}

	sale, err := ctrl.getSaleByID.Execute(int32(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, sale)
}
