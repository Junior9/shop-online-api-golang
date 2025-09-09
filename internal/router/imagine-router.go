package router

import "github.com/gin-gonic/gin"

var BASE_IMAGINE_URL string = "/api/imagine/"

func StartImagineRouter(router *gin.Engine) {

	//Create a new imagine to a product
	router.POST(BASE_IMAGINE_URL+":id", func(c *gin.Context) {

	})

	//Update a product
	router.DELETE(BASE_IMAGINE_URL+":id", func(c *gin.Context) {

	})

	//Get all products
	router.GET(BASE_IMAGINE_URL+"all/:id", func(c *gin.Context) {

	})

}
