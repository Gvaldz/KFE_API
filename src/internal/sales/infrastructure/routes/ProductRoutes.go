package routers

import (
	"kfe/src/internal/sales/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

type SaleRoutes struct {
	createController  *controllers.CreateSaleController
}

func NewSaleRoutes(
	create *controllers.CreateSaleController,
) *SaleRoutes {
	return &SaleRoutes{
		createController:  create,
	}
}

func (r *SaleRoutes) AttachRoutes(router *gin.Engine) {
	saleGroup := router.Group("/sales")
	{
		saleGroup.POST("", r.createController.Create)
	}
}
