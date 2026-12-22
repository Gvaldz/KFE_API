package cmd

import (
	
	"log"
	"kfe/src/core"
	"kfe/src/server"
	productDeps "kfe/src/internal/products/infrastructure/dependences"
)


func Init() {
	db, err := core.ConnectDB()
	if err != nil {
		log.Fatal("Error al conectar a la base de datos:", err)
	}

	productDependencies := productDeps.NewProductDependencies(db)
	productRoutes := productDependencies.GetRoutes()

	server.Run(productRoutes)

}