package handlers

import (
	"net/http"
	"strconv"

	"github.com/Junior9/internal/domain"
	"github.com/Junior9/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateProduct(c *gin.Context, db *gorm.DB) {
	request := domain.RequestProduct{}
	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	newProduct := services.CreateProduct(request, db)
	c.JSON(http.StatusCreated, newProduct)
}

func UpdateProduct(c *gin.Context, db *gorm.DB) {
	request := domain.RequestProduct{}
	idParam, errIdP := strconv.Atoi(c.Param("id"))
	if errIdP != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": errIdP.Error()})
		return
	}

	err := c.ShouldBindJSON(&request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	productUpdated := services.UpdateProduct(idParam, request, db)
	c.JSON(http.StatusOK, productUpdated)
}

func GetProductById(c *gin.Context, db *gorm.DB) {
	idParam, errIdP := strconv.Atoi(c.Param("id"))
	if errIdP != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": errIdP.Error()})
		return
	}
	product, err := services.GetProductById(idParam, db)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, product)
}

func GetAllProducts(c *gin.Context, db *gorm.DB) {
	products := services.GetAllProducts(db)
	c.JSON(http.StatusOK, products)
}

func DeleteProductById(c *gin.Context, db *gorm.DB) {
	idParam, errIdP := strconv.Atoi(c.Param("id"))
	if errIdP != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": errIdP.Error()})
		return
	}
	services.DeleteProductById(idParam, db)
}
