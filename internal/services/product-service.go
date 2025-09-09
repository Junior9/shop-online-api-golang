package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/Junior9/internal/domain"
	"gorm.io/gorm"
)

func CreateProduct(request domain.RequestProduct, db *gorm.DB) domain.Product {
	newProduct := domain.Product{
		Title:       request.Title,
		Description: request.Description,
		CreatedAt:   time.Now(),
		Price:       request.Price,
		Amount:      request.Amount,
	}
	db.Create(&newProduct)
	return newProduct
}

func UpdateProduct(id int, request domain.RequestProduct, db *gorm.DB) domain.Product {
	var product domain.Product
	db.Find(&product, id)
	db.Model(&product).Updates(domain.Product{Title: request.Title, Description: request.Description, Price: request.Price})
	return product
}

func GetProductById(id int, db *gorm.DB) (domain.Product, error) {
	var product domain.Product
	result := db.Find(&product, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		product := domain.Product{}
		return product, fmt.Errorf("user not found")
	} else if result.Error != nil {
		product := domain.Product{}
		return product, fmt.Errorf("query error")
	}
	return product, nil
}

func GetAllProducts(db *gorm.DB) []domain.Product {
	var todos []domain.Product
	db.Find(&todos)
	return todos
}

func DeleteProductById(id int, db *gorm.DB) {
	var product domain.Product
	db.Find(&product, id)
	db.Delete(product)
}
