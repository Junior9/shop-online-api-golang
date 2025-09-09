package services

import (
	"errors"
	"fmt"

	"github.com/Junior9/internal/domain"
	"gorm.io/gorm"
)

func CreateCart(cart domain.Cart, db *gorm.DB) (domain.Cart, error) {
	result := db.Create(&cart)
	if result.Error != nil {
		cart := domain.Cart{}
		return cart, fmt.Errorf("query error")
	}
	return cart, nil
}

func UpdateCart(cart domain.Cart, db *gorm.DB) domain.Cart {

	db.Model(&cart).Updates(domain.Cart{Products: cart.Products})
	return cart
}

func GetCartByID(id int, db *gorm.DB) (domain.Cart, error) {
	cart := domain.Cart{}
	result := db.Find(&cart, id)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		cart := domain.Cart{}
		return cart, fmt.Errorf("not found")
	} else if result.Error != nil {
		cart := domain.Cart{}
		return cart, fmt.Errorf("query error")
	}
	return cart, nil
}

func GetCartByUserID(id int, db *gorm.DB) (domain.Cart, error) {
	carts := []domain.Cart{}
	result := db.Where("UserID = ?", id).Find(&carts)
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		cart := domain.Cart{}
		return cart, fmt.Errorf("not found")
	} else if result.Error != nil {
		cart := domain.Cart{}
		return cart, fmt.Errorf("query error")
	}
	return carts[0], nil
}
