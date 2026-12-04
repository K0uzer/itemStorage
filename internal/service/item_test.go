package service_test

import (
	"OOP/itemStorage/internal/model"
	"OOP/itemStorage/internal/service"
	"errors"
	"strconv"
	"testing"
)

type FakeItemService struct {
	items map[string]model.Item
	nextID int
}

func NewFakeItemService() *FakeItemService {
	return &FakeItemService{
		items: make(map[string]model.Item),
		nextID: 1,
	}
}

func (f *FakeItemService) GetAll() ([]model.Item, error) {
    result := make([]model.Item, 0, len(f.items))
    for _, item := range f.items {
        result = append(result, item)
    }
    return result, nil
}
 
func (f *FakeItemService) GetByID(id string) (model.Item, error) {
    item, ok := f.items[id]
    if !ok {
        return model.Item{}, model.ErrNotFound
    }
    return item, nil
}
 
func (f *FakeItemService) Create(item model.Item) (model.Item, error) {
    item.ID = strconv.Itoa(f.nextID)
    f.nextID++
    f.items[item.ID] = item
    return item, nil
}
 
func (f *FakeItemService) Update(item model.Item) error {
    if _, ok := f.items[item.ID]; !ok {
        return model.ErrNotFound
    }
    f.items[item.ID] = item
    return nil
}
 
func (f *FakeItemService) Delete(id string) error {
    if _, ok := f.items[id]; !ok {
        return model.ErrNotFound
    }
    delete(f.items, id)
    return nil
}

func TestCreate(t *testing.T) {
	tests := []struct {
		name string
		item model.Item
		wantError bool
		errType any
	} {
		{
            name:    "пустой title",
            item:    model.Item{Title: "", Price: 100},
            wantError: true,
            errType: &model.ValidationError{},
        },
        {
            name:    "отрицательная цена",
            item:    model.Item{Title: "Товар", Price: -1},
            wantError: true,
            errType: &model.ValidationError{},
        },
        {
            name:    "валидный item",
            item:    model.Item{Title: "Товар", Price: 999},
            wantError: false,
        },
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := service.NewItemService(NewFakeItemService())
			created, err := svc.Create(tt.item)

			if tt.wantError {
				if err == nil {
					t.Fatal("должна быть ошибка - получили nil")
				}
				if tt.errType != nil {
					var ve *model.ValidationError
					if !errors.As(err, &ve) {
						t.Errorf("ожидали ValidationError, получили: %v", err)
					}
				}
				return
			}

			if err != nil {
                t.Fatalf("не ожидали ошибку: %v", err)
            }
            if created.ID == "" {
                t.Error("ID должен быть присвоен")
            }
            if created.Title != tt.item.Title {
                t.Errorf("title: got %q, want %q", created.Title, tt.item.Title)
            }
		})
	}
}

func TestGetID_NotFound(t *testing.T) {
	svc := service.NewItemService(NewFakeItemService())

	_, err := svc.GetByID("999")
	if !errors.Is(err, model.ErrNotFound) {
		t.Errorf("ожидали ErrNotFound, получили: %v", err)
	}
}

func TestDelete_NotFound(t *testing.T) {
	svc :=service.NewItemService(NewFakeItemService())

	err := svc.Delete("999")
	if !errors.Is(err, model.ErrNotFound) {
		t.Errorf("ожидали ErrNotFound, получили: %v", err)
	}
}