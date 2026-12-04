package service

import (
	"OOP/itemStorage/internal/model"
	"OOP/itemStorage/internal/repository"
	"fmt"
)

type ItemService struct {
	repo repository.ItemReposetory
}

func NewItemService(repo repository.ItemReposetory) *ItemService {
	return &ItemService{
		repo: repo,
	}
}

func validationItem(item model.Item) error {
	if item.Title == "" {
		return &model.ValidationError{
			Field:   "title",
			Message: "пустое поле",
		}
	}
	if item.Price < 0 {
		return &model.ValidationError{
			Field:   "price",
			Message: "не может быть отрицательной",
		}
	}

	return nil
}

func (s *ItemService) Create(item model.Item) (model.Item, error) {
	err := validationItem(item)
	if err != nil {
		return model.Item{}, fmt.Errorf("validation error: %w", err)
	}

	result, errRep := s.repo.Create(item)
	if errRep != nil {
		return model.Item{}, fmt.Errorf("service create: %w", errRep)
	}
	return result, nil
}

func (s *ItemService) Update(id string, item model.Item) (model.Item, error) {
	errValid := validationItem(item)
	if errValid != nil {
		return model.Item{}, fmt.Errorf("validation error: %w", errValid)
	}

	item.ID = id
	errUpdate := s.repo.Update(item)
	if errUpdate != nil {
		return model.Item{}, fmt.Errorf("service update %q: %w", id, errUpdate)
	}

	return item, nil
}

func (s *ItemService) GetByID(id string) (model.Item, error) {
	result, errGet := s.repo.GetByID(id)
	if errGet != nil {
		return model.Item{}, fmt.Errorf("service getByid %q: %w", id, errGet)
	}

	return result, nil
}

func (s *ItemService) GetAll() ([]model.Item, error) {
	result, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("service getAll: %w", err)
	}

	return result, nil
}

func (s *ItemService) Delete(id string) error {
	err := s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("service delete - %q: %w", id, err)
	}
	
	return nil
}