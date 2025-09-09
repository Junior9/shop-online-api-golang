package handlers

import (
	"net/http"
	"strconv"

	"github.com/Junior9/internal/domain"
	"github.com/Junior9/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateUserHandler(c *gin.Context, db *gorm.DB) {

	request := domain.RequestUser{}
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	userCreated := services.CreateUser(request, db)
	c.JSON(http.StatusCreated, userCreated)

}

func GetUserByIdHandler(c *gin.Context, db *gorm.DB) {

	idParam, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	}

	user, err := services.GetUserById(idParam, db)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	}
	c.JSON(http.StatusOK, user)
}

func DeleteUserById(c *gin.Context, db *gorm.DB) {

	idParam, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
	}
	services.DeleteUserById(idParam, db)
	c.JSON(http.StatusOK, "OK")
}
