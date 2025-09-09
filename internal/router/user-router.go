package router

import (
	"github.com/Junior9/internal/handlers"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var BASE_USER_URL string = "/api/user/"

func StartUserRouter(router *gin.Engine, db *gorm.DB) *gin.Engine {

	//Create a new user
	router.POST(BASE_USER_URL, func(c *gin.Context) {
		handlers.CreateUserHandler(c, db)
	})

	//Get user by user Id
	router.GET(BASE_USER_URL+":id", func(c *gin.Context) {
		handlers.GetUserByIdHandler(c, db)
	})

	//Delete user by user Id
	router.DELETE(BASE_USER_URL+":id", func(c *gin.Context) {
		handlers.DeleteUserById(c, db)
	})

	return router
}
