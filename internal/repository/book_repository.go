package repository

import "github.com/basbas2812/MyProject/internal/model"

type BookRepository interface {
	Create(book *model.Book) error
	FindByID(id uint) (*model.Book, error)
	FindAll() ([]model.Book, error)
	FindByUserID(userID uint) ([]model.Book, error)
	Update(book *model.Book) error
	Delete(id uint) error
}
