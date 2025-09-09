package handlers

import (
	"net/http"

	"github.com/Junior9/internal/domain"
	"github.com/Junior9/internal/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func CreateOrderHandler(c *gin.Context, db *gorm.DB) {

	request := domain.RequestOrder{}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	cartId := request.CartId
	cart, err := services.GetCartByID(cartId, db)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	order := domain.Order{
		UserId:      cart.UserID,
		ProductsIds: []int{1, 3},
		Total:       10.0,
		Status:      "PENDING",
	}

	orderCreated := services.CreateOrder(order, db)

	//Send notification

	c.JSON(http.StatusCreated, orderCreated)
}
