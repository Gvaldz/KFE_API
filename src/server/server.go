package server

import (
	productRoutes "kfe/src/internal/products/infrastructure/routes"
	saleRoutes "kfe/src/internal/sales/infrastructure/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Run(
	productRoutes *productRoutes.ProductRoutes,
	saleRoutes *saleRoutes.SaleRoutes,
) {
	r := gin.Default()
	r.Static("/uploads", "./uploads")

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	productRoutes.AttachRoutes(r)
	saleRoutes.AttachRoutes(r)

	r.Run(":8080")
}
