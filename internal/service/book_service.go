package service

import (
	"github.com/basbas2812/MyProject/internal/model"
	"github.com/basbas2812/MyProject/internal/repository"
)

type BookService struct {
	repo repository.BookRepository
}

func NewBookService(repo repository.BookRepository) *BookService {
	return &BookService{repo}
}

func (s *BookService) CreateBook(book *model.Book) error {
	return s.repo.Create(book)
}

func (s *BookService) GetBookByID(id uint) (*model.Book, error) {
	return s.repo.FindByID(id)
}

func (s *BookService) GetBooksByUser(userID uint) ([]model.Book, error) {
	return s.repo.FindByUserID(userID)
}

func (s *BookService) UpdateBook(book *model.Book) error {
	return s.repo.Update(book)
}

func (s *BookService) DeleteBook(id uint) error {
	return s.repo.Delete(id)
}
