package service

import (
	"errors"
	"fmt"

	"listsapi/internal/model"
	"listsapi/internal/repository/mem"
)

var (
	ErrValidation = errors.New("validation failed")
)

type Repository interface {
	Create(title string) (model.List, error)
	GetByID(id string) (model.List, error)
	UpdateTitle(id, title string) (model.List, error)
	Delete(id string) error
	List(limit, offset int) ([]model.List, int, error)
}

type ListService struct {
	repository Repository
}

func NewListService(repository Repository) *ListService {
	return &ListService{repository: repository}
}

func (s *ListService) Create(title string) (model.List, error) {
	if err := validateTitle(title); err != nil {
		return model.List{}, err
	}
	return s.repository.Create(title)
}

func (s *ListService) Get(id string) (model.List, error) {
	return s.repository.GetByID(id)
}

func (s *ListService) UpdateTitle(id, title string) (model.List, error) {
	if err := validateTitle(title); err != nil {
		return model.List{}, err
	}
	return s.repository.UpdateTitle(id, title)
}

func (s *ListService) Delete(id string) error {
	return s.repository.Delete(id)
}

func (s *ListService) List(limit, offset int) ([]model.List, int, error) {
	return s.repository.List(limit, offset)
}

func validateTitle(title string) error {
	n := len(title)
	if n < 1 || n > 100 {
		return fmt.Errorf("%w: title must be 1..100 chars", ErrValidation)
	}
	return nil
}

func IsNotFound(err error) bool {
	return errors.Is(err, mem.ErrNotFound)
}

func IsValidation(err error) bool {
	return errors.Is(err, ErrValidation)
}
