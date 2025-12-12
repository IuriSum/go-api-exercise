package controller

import (
	"go-api/model"
	"net/http"

	"github.com/gin-gonic/gin"
)

type productController struct{}

func NewProductController() productController {
	return productController{}
}

func (pc *productController) GetProducts(ctx *gin.Context) {
	products := []model.Product{
		{ID: 1, Name: "Product A", Price: 10.0},
		{ID: 2, Name: "Product B", Price: 20.0},
	}
	ctx.JSON(http.StatusOK, products)
}
