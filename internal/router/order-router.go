package router

import (
	"github.com/Junior9/internal/handlers"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var BASE_ORDER_URL string = "/api/order/"

func StartOrderRouter(router *gin.Engine, db *gorm.DB) *gin.Engine {

	router.POST(BASE_ORDER_URL, func(c *gin.Context) {
		handlers.CreateOrderHandler(c, db)
	})

	return router
}
