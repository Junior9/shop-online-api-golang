package services

import (
	"errors"
	"fmt"
	"time"

	"github.com/Junior9/internal/domain"
	"gorm.io/gorm"
)

func CreateUser(request domain.RequestUser, db *gorm.DB) domain.User {
	newUser := domain.User{
		Name:     request.Name,
		Email:    request.Email,
		Password: request.Password,
		CreateAt: time.Now(),
	}
	db.Create(&newUser)
	return newUser
}

func GetUserById(id int, db *gorm.DB) (domain.User, error) {
	var user domain.User
	result := db.Find(&user, id)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		user := domain.User{}
		return user, fmt.Errorf("user not found")
	} else if result.Error != nil {
		user := domain.User{}
		return user, fmt.Errorf("query error")
	}
	return user, nil
}

func DeleteUserById(id int, db *gorm.DB) {
	var user domain.User
	db.Find(&user, id)
	db.Delete(&user)
}
