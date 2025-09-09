package domain

import "time"

type Product struct {
	ID          int       `json:"productId" gorm:primaryKey`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"createAt"`
	Amount      int       `json:"amount"`
	Price       float32   `json:"price"`
}
