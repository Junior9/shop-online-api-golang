package router

import (
	"github.com/Junior9/internal/handlers"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var BASE_CART_URL string = "/api/cart/"

func StartCartRouter(router *gin.Engine, db *gorm.DB) *gin.Engine {

	router.POST(BASE_CART_URL, func(c *gin.Context) {
		handlers.AddProductToCartHandler(c, db)
	})

	router.POST(BASE_CART_URL+"delete", func(c *gin.Context) {
		handlers.DeleteProductToCartHandler(c, db)
	})

	return router
}
