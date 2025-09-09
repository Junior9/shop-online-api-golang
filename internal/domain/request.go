package domain

type RequestUser struct {
	Name     string
	Email    string
	Password string
}

type RequestProduct struct {
	Title       string
	Description string
	Price       float32
	Amount      int
}

type RequestProductAmount struct {
	Amount int
}

type RequestCartAddProduct struct {
	UserID    int
	ProductID int
	Amount    int
}

type RequestOrder struct {
	CartId int
}
