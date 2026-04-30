package application

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"SalesTracker/internal/domain/entities"
	"SalesTracker/internal/domain/repository"
)

type ItemService struct {
	items repository.ItemRepository
}

func NewItemService(items repository.ItemRepository) *ItemService {
	return &ItemService{items: items}
}

func (s *ItemService) Create(ctx context.Context, itemType entities.ItemType, amount float64, category string, occurredAt time.Time, note string) (*entities.Item, error) {
	item, err := entities.NewItem(itemType, amount, category, occurredAt, note)
	if err != nil {
		return nil, fmt.Errorf("create item: %w", err)
	}

	if err = s.items.Create(ctx, item); err != nil {
		return nil, fmt.Errorf("create item: %w", err)
	}

	return item, nil
}

func (s *ItemService) Update(ctx context.Context, id uuid.UUID, itemType entities.ItemType, amount float64, category string, occurredAt time.Time, note string) (*entities.Item, error) {
	item, err := s.items.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}

	if err = item.SetFields(itemType, amount, category, occurredAt, note); err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}

	if err = s.items.Update(ctx, item); err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}

	return item, nil
}

func (s *ItemService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.items.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete item: %w", err)
	}
	return nil
}

func (s *ItemService) Get(ctx context.Context, id uuid.UUID) (*entities.Item, error) {
	item, err := s.items.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}
	return item, nil
}

func (s *ItemService) List(ctx context.Context, filter entities.ListFilter) ([]*entities.Item, error) {
	items, err := s.items.List(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	return items, nil
}
