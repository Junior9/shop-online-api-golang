package domain

type Order struct {
	ID          int
	UserId      int
	ProductsIds []int
	Total       float32
	Status      string
}
