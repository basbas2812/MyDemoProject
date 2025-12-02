package repository

import (
	"github.com/basbas2812/MyProject/internal/model"

	"gorm.io/gorm"
)

type bookRepositoryImpl struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) BookRepository {
	return &bookRepositoryImpl{db}
}

func (r *bookRepositoryImpl) Create(book *model.Book) error {
	return r.db.Create(book).Error
}

func (r *bookRepositoryImpl) FindByID(id uint) (*model.Book, error) {
	var book model.Book
	if err := r.db.First(&book, id).Error; err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *bookRepositoryImpl) FindAll() ([]model.Book, error) {
	var books []model.Book
	if err := r.db.Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *bookRepositoryImpl) FindByUserID(userID uint) ([]model.Book, error) {
	var books []model.Book
	if err := r.db.Where("user_id = ?", userID).Find(&books).Error; err != nil {
		return nil, err
	}
	return books, nil
}

func (r *bookRepositoryImpl) Update(book *model.Book) error {
	return r.db.Save(book).Error
}

func (r *bookRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&model.Book{}, id).Error
}
