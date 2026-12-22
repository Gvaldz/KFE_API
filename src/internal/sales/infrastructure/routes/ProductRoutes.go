package routers

import (
	"kfe/src/internal/sales/infrastructure/controllers"
	"github.com/gin-gonic/gin"
)

type SaleRoutes struct {
	createSaleController  *controllers.CreateSaleController
	getAllSalesController *controllers.GetAllSalesController
}

func NewSaleRoutes(
	create *controllers.CreateSaleController,
	getAll *controllers.GetAllSalesController,
) *SaleRoutes {
	return &SaleRoutes{
		createSaleController:  create,
		getAllSalesController: getAll,
	}
}

func (r *SaleRoutes) AttachRoutes(router *gin.Engine) {
	saleGroup := router.Group("/sales")
	{
		saleGroup.POST("", r.createSaleController.Create)
		saleGroup.GET("", r.getAllSalesController.GetAll)
	}
}
