package routes

import (
	"kfe/src/internal/products/infrastructure/controllers"

	"github.com/gin-gonic/gin"
)

type ProductRoutes struct {
	createController  *controllers.CreateProductController
	getAllController  *controllers.GetAllProductsController
	getByIDController *controllers.GetProductByIDController
	updateController  *controllers.UpdateProductController
	deleteController  *controllers.DeleteProductController
}

func NewProductRoutes(
	create *controllers.CreateProductController,
	getAll *controllers.GetAllProductsController,
	getByID *controllers.GetProductByIDController,
	update *controllers.UpdateProductController,
	delete *controllers.DeleteProductController,
) *ProductRoutes {
	return &ProductRoutes{
		createController:  create,
		getAllController:  getAll,
		getByIDController: getByID,
		updateController:  update,
		deleteController:  delete,
	}
}

func (r *ProductRoutes) AttachRoutes(router *gin.Engine) {
	productGroup := router.Group("/products")
	{
		productGroup.POST("", r.createController.Create)
		productGroup.GET("", r.getAllController.GetAll)
		productGroup.GET("/:id", r.getByIDController.GetByID)
		productGroup.PUT("/:id", r.updateController.Update)
		productGroup.DELETE("/:id", r.deleteController.Delete)
	}
}
