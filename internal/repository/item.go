package repository

import (
	"OOP/itemStorage/internal/model"
	"fmt"
	"strconv"
	"sync"
)

type ItemReposetory interface {
	GetAll() ([]model.Item, error)
	GetByID(id string) (model.Item, error)
	Create(item model.Item) (model.Item, error)
	Update(item model.Item) error
	Delete(id string) error
}

type InMemoryItemRepo struct {
	repo map[string]model.Item
	mu sync.Mutex
	nextId int
}

func NewInMemoryItemRepo() *InMemoryItemRepo {
	return &InMemoryItemRepo {
		repo: make(map[string]model.Item),
		nextId: 1,
	}
}

func (r *InMemoryItemRepo) GetAll() ([]model.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	rep := []model.Item{}

	for _, el := range r.repo {
		rep = append(rep, el)
	}

	return rep, nil
}

func (r *InMemoryItemRepo) GetByID(id string) (model.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	data, ok := r.repo[id]
	if !ok {
		return model.Item{}, fmt.Errorf("get item %q: %w", id, model.ErrNotFound) 
	}

	return data, nil
}

func (r *InMemoryItemRepo) Create(item model.Item) (model.Item, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	item.ID = strconv.Itoa(r.nextId)
	r.repo[item.ID] = item
	r.nextId += 1

	return item, nil 
}

func (r *InMemoryItemRepo) Update(item model.Item) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.repo[item.ID]; !ok {
		return fmt.Errorf("update item %q: %w", item.ID, model.ErrNotFound)
	}
	r.repo[item.ID] = item
	return nil
}

func (r *InMemoryItemRepo) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.repo[id]; !ok {
		return fmt.Errorf("delete item %q: %w", id, model.ErrNotFound) 
	}
	delete(r.repo, id)
	return nil
}


