package service

import (
	"errors"
	"golang-crud-repository/internal/model"
	"golang-crud-repository/internal/store"
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service {
	return &Service{
		store: s,
	}
}

func (s *Service) GetAllBooks() ([]*model.Libro, error) {
	libros, err := s.store.GetAll()
	if err != nil {
		return nil, err
	}
	return libros, nil
}

func (s *Service) GetBookById(id int) (*model.Libro, error) {
	return s.store.GetById(id)
}

func (s *Service) CreateBook(book *model.Libro) (*model.Libro, error) {
	if book.Titulo == "" {
		return nil, errors.New("el título no puede estar vacío")
	}
	return s.store.Create(book)
}

func (s *Service) UpdateBook(id int, book *model.Libro) (*model.Libro, error) {
	if book.Titulo == "" {
		return nil, errors.New("el título no puede estar vacío")
	}
	return s.store.Update(id, book)
}

func (s *Service) DeleteBook(id int) error {
	if _, err := s.store.GetById(id); err != nil {
		return errors.New("libro no encontrado")
	}
	return s.store.Delete(id)
}
