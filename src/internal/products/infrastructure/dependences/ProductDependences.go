package dependences

import (
	"database/sql"
	"kfe/src/internal/products/application"
	"kfe/src/internal/products/infrastructure/controllers"
	routes "kfe/src/internal/products/infrastructure/routes"
	repositories "kfe/src/internal/products/infrastructure/repositories"
)

type ProductDependencies struct {
	DB *sql.DB
}

func NewProductDependencies(db *sql.DB) *ProductDependencies {
	return &ProductDependencies{
		DB: db,
	}
}

func (d *ProductDependencies) GetRoutes() *routes.ProductRoutes {
	productRepo := repositories.NewProductRepositoryImpl(d.DB)

	createProductUseCase := application.NewCreateProductUseCase(productRepo)
	getAllProductsUseCase := application.NewGetAllProductsUseCase(productRepo)
	getProductByIDUseCase := application.NewGetProductByIDUseCase(productRepo)
	getProductsByCategoryUseCase := application.NewGetProductByCategoryUseCase(productRepo)
	updateProductUseCase := application.NewUpdateProductUseCase(productRepo)
	deleteProductUseCase := application.NewDeleteProductUseCase(productRepo)

	createProductController := controllers.NewCreateProductController(createProductUseCase)
	getAllProductsController := controllers.NewGetAllProductsController(getAllProductsUseCase)
	getProductByIDController := controllers.NewGetProductByIDController(getProductByIDUseCase)
	getProductsByCategoryController := controllers.NewGetProductByCategoryController(getProductsByCategoryUseCase)
	updateProductController := controllers.NewUpdateProductController(updateProductUseCase, getProductByIDUseCase)
	deleteProductController := controllers.NewDeleteProductController(deleteProductUseCase)

	return routes.NewProductRoutes(
		createProductController,
		getAllProductsController,
		getProductByIDController,
		getProductsByCategoryController,
		updateProductController,
		deleteProductController,
	)
}
