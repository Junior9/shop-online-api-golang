package services

import (
	"github.com/Junior9/internal/domain"
	"gorm.io/gorm"
)

func CreateOrder(order domain.Order, db *gorm.DB) domain.Order {
	db.Create(&order)
	return order
}
