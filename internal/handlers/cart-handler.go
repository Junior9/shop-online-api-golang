package handlers

import (
	"net/http"

	"github.com/Junior9/internal/domain"
	"github.com/Junior9/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func AddProductToCartHandler(c *gin.Context, db *gorm.DB) {
	request := domain.RequestCartAddProduct{}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	userId := request.UserID
	productId := request.ProductID
	amount := request.Amount

	//Verify if user exis
	_, err := services.GetUserById(userId, db)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	//Verify if product exists
	product, err := services.GetProductById(productId, db)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	//Verify amount is enought
	if product.Amount < amount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "There is not enought amount of the product : " + product.Title})
	}

	cart, err := services.GetCartByUserID(userId, db)
	if err != nil {
		//Create new cart
		products := []domain.Product{product}
		newCart := domain.Cart{
			UserID:   userId,
			Products: products,
		}
		cart, err := services.CreateCart(newCart, db)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "To create the product : " + product.Title})
			return
		}
		c.JSON(http.StatusOK, cart)
	} else {
		cart.Products = append(cart.Products, product)
		//Update cart
		cartUpdated := services.UpdateCart(cart, db)
		c.JSON(http.StatusOK, cartUpdated)
	}
}

func DeleteProductToCartHandler(c *gin.Context, db *gorm.DB) {

	request := domain.RequestCartAddProduct{}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	userId := request.UserID
	productId := request.ProductID

	//Verify if user exis
	_, err := services.GetUserById(userId, db)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	//Verify if product exists
	cart, err := services.GetCartByUserID(userId, db)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	for index, product := range cart.Products {
		if product.ID == productId {
			cart.Products = append(cart.Products[:index], cart.Products[index+1:]...)
			break
		}
	}

	cartUpdated := services.UpdateCart(cart, db)
	c.JSON(http.StatusOK, cartUpdated)
}
