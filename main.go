package main

import (
	"GoAPI-1/app/config"
	"GoAPI-1/app/middleware/postgressql"
	"GoAPI-1/app/repository/studentRepository"
	"GoAPI-1/app/student"
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

	//Go ORM
	gormDB, err = postgressql.InitGORM(db)

	if err != nil {
		log.Fatalf("%v", err)
	}

	std := r.Group("/api/students")
	{
		std.POST("/create", NewStudentAPI().CreateStudent)
	}

	addr := fmt.Sprintf(":%d", cfg.App.Port)

	log.Printf("🚀 %s running at http://localhost%s", cfg.App.Name, addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func NewStudentAPI() student.Handler {
	repo := studentRepository.NewRepository(gormDB)
	ser := student.NewService(repo)
	return student.NewHandler(ser)
}
