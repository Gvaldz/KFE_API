package routers

import (
	"kfe/src/internal/sales/infrastructure/controllers"
	"github.com/gin-gonic/gin"
)

type SaleRoutes struct {
	createSaleController  *controllers.CreateSaleController
	getAllSalesController *controllers.GetAllSalesController
	getSaleByIDController   *controllers.GetSaleByIDController
}

func NewSaleRoutes(
	create *controllers.CreateSaleController,
	getAll *controllers.GetAllSalesController,
	getByID *controllers.GetSaleByIDController,
) *SaleRoutes {
	return &SaleRoutes{
		createSaleController:  create,
		getAllSalesController: getAll,
		getSaleByIDController: getByID,
	}
}

func (r *SaleRoutes) AttachRoutes(router *gin.Engine) {
	saleGroup := router.Group("/sales")
	{
		saleGroup.POST("", r.createSaleController.Create)
		saleGroup.GET("", r.getAllSalesController.GetAll)
		saleGroup.GET("/:id", r.getSaleByIDController.GetByID)
	}
}
