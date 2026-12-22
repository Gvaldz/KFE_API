package dependences

import (
	"database/sql"
	"kfe/src/internal/sales/application"
	"kfe/src/internal/sales/infrastructure/repositories"
	"kfe/src/internal/sales/infrastructure/controllers"
	routes "kfe/src/internal/sales/infrastructure/routes"
)

type SaleDependencies struct {
	DB *sql.DB
}

func NewSaleDependencies(db *sql.DB) *SaleDependencies {
	return &SaleDependencies{
		DB: db,
	}
}

func (d *SaleDependencies) GetRoutes() *routes.SaleRoutes {
	saleRepo := repositories.NewSaleRepo(d.DB)

	createSaleUseCase := application.NewCreateSaleUseCase(saleRepo)
	getAllSalesUseCase := application.NewGetAllSalesUseCase(saleRepo)
	getSaleByIDUseCase := application.NewGetSaleByIDUseCase(saleRepo)

	createSaleController := controllers.NewCreateSaleController(createSaleUseCase)
	getAllSalesController := controllers.NewGetAllSalesController(getAllSalesUseCase)
    getSaleByIDController := controllers.NewGetSaleByIDController(getSaleByIDUseCase)

	return routes.NewSaleRoutes(
		createSaleController,
		getAllSalesController,
		getSaleByIDController,
	)
}
