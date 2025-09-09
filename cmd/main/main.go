package main

import (
	"fmt"

	"github.com/Junior9/internal/domain"
	"github.com/Junior9/internal/router"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {

	r := gin.Default()

	// Configuração da string de conexão
	dsn := "root:adm@tcp(127.0.0.1:3306)/shop-online"

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("falha ao conectar no banco: " + err.Error())
	}

	fmt.Println("Conectado ao MySQL com sucesso ✅")
	db.AutoMigrate(&domain.User{})
	db.AutoMigrate(&domain.Product{})
	db.AutoMigrate(&domain.Cart{})
	db.AutoMigrate(&domain.Order{})

	r = router.StartUserRouter(r, db)
	r = router.StartProductRouter(r, db)
	r = router.StartCartRouter(r, db)
	r = router.StartOrderRouter(r, db)
	fmt.Println("Start shop-api")
	r.Run()

}
