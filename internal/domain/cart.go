package domain

type Cart struct {
	ID       int       `json:"CartId" gorm:primaryKey`
	UserID   int       `json:"userId"`
	Products []Product `json:"products" gorm:"many2many:products"`
}
