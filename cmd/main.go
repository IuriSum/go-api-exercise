package main

import (
	"go-api/controller"
	"go-api/db"
	"go-api/repository"
	"go-api/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	dbConn, err := db.ConnectDB()
	if err != nil {
		panic(err)
	}

	// initialize repositories
	ProductRepository := repository.NewProductRepository(dbConn)
	// initalize usecases
	ProductUsecase := usecase.NewProductUsecase(ProductRepository)
	// initialize Controllers
	productController := controller.NewProductController(ProductUsecase)

	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})

	server.GET("/products", productController.GetProducts)
	server.POST("/product/create", productController.CreateProduct)
	// insere param de produto na rota
	server.GET("/product/:id", productController.GetProductById)

	// Inicializa o servidor
	server.Run(":8000")
}
