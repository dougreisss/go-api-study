package main

import (
	"go-api/controller"
	"go-api/db"
	"go-api/repository"
	"go-api/usercase"

	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()

	dbConnection, err := db.ConnectDB()

	if err != nil {
		panic(err)
	}

	// Camada de repository
	productRepository := repository.NewProductRepository(dbConnection)

	// Camada de usecase
	productUseCase := usercase.NewProductUsecase(productRepository)

	// Camada de controllers
	productController := controller.NewProductController(productUseCase)

	server.GET("/products", productController.GetProducts)
	server.GET("/product/:productId", productController.GetProductById)
	server.POST("/product", productController.CreateProduct)
	server.PUT("/product/:productId", productController.UpdateProduct)
	server.DELETE("/product/:productId", productController.DeleteProduct)

	server.Run(":8000")

}
