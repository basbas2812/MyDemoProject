package main

import (
	"github.com/basbas2812/MyProject/internal/api"
	"github.com/basbas2812/MyProject/internal/model"
	"github.com/basbas2812/MyProject/internal/repository"
	"github.com/basbas2812/MyProject/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := "host=localhost user=postgres password=mypassword dbname=postgres port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	db.AutoMigrate(&model.User{}, &model.Book{})

	// Repository
	bookRepo := repository.NewBookRepository(db)

	// Service
	bookService := service.NewBookService(bookRepo)

	// Handler
	bookHandler := api.NewBookHandler(bookService)

	r := gin.Default()
	r.POST("/books", bookHandler.CreateBook)
	r.GET("/books/:id", bookHandler.GetBookByID)

	r.Run(":8081")
}
