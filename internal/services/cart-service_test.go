package services

import (
	"testing"

	"github.com/Junior9/internal/domain"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("falha ao conectar no banco em memória: %v", err)
	}

	// Migrar o modelo
	if err := db.AutoMigrate(&domain.Cart{}); err != nil {
		t.Fatalf("falha ao migrar schema: %v", err)
	}

	return db
}

func createCartDefault(t *testing.T) domain.Cart {
	db := setupTestDB(t)
	cart := domain.Cart{
		UserID:   1,
		Products: []domain.Product{},
	}
	cartCreated, err := CreateCart(cart, db)
	if err != nil {
		t.Error("Erro to create a new cart")
	}
	return cartCreated
}

func TestCreateCartTest(t *testing.T) {
	cartCreated := createCartDefault(t)
	if cartCreated.ID == 0 {
		t.Error("Erro to create a new cart")
	}
}

func TestGetByIdCartTest(t *testing.T) {
	db := setupTestDB(t)
	createCartDefault(t)
	cartCreated := createCartDefault(t)
	cart, err := GetCartByID(cartCreated.ID, db)
	if err != nil {
		t.Error("Erro to get a cart")
	}
	if cart.ID != cartCreated.ID {
		t.Error("Erro to get a cart")
	}
}
