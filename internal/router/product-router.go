package router

import (
	"github.com/Junior9/internal/handlers"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var BASE_PRODUCT_URL string = "/api/product/"

func StartProductRouter(router *gin.Engine, db *gorm.DB) *gin.Engine {

	//Create a new product
	router.POST(BASE_PRODUCT_URL, func(c *gin.Context) {
		handlers.CreateProduct(c, db)
	})

	//Update a product
	router.PUT(BASE_PRODUCT_URL+":id", func(c *gin.Context) {
		handlers.UpdateProduct(c, db)
	})

	//Get all products
	router.GET(BASE_PRODUCT_URL+"all", func(c *gin.Context) {
		handlers.GetAllProducts(c, db)
	})

	//Get a product by id
	router.GET(BASE_PRODUCT_URL+":id", func(c *gin.Context) {
		handlers.GetProductById(c, db)
	})

	//Delete a product by id
	router.DELETE(BASE_PRODUCT_URL+":id", func(c *gin.Context) {
		handlers.DeleteProductById(c, db)
	})

	return router
}
