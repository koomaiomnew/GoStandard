package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"honnef.co/go/tools/config"
)

var (
	gormDB = &gorm.DB{}
)

func main() {
	cfg := config.Load("config.yml")

	db, err := postgressql.InitPostgreSQL(cfg.Database)
	if err != nil {
		log.Fatalf("%v", err)
	}
	defer func() {
		if closeErr := postgressql.ClosePostgreSQL(db); closeErr != nil {
			log.Printf("%v", closeErr)
		}
	}()

	gin.SetMode(cfg.App.Mode)

	r := gin.New()
	r.Use(postgressql.PostgreSQL(db))

	gormDB, err = postgressql.InitGORM(db)

	if err != nil {
		log.Fatalf("%v", err)
	}

	addr := fmt.Sprintf(":%d", cfg.App.Port)

	log.Printf("🚀 %s running at http://localhost%s", cfg.App.Name, addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func NewAccountAPI() {

}
