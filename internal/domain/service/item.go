package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"SalesTracker/internal/domain/entities"
)

type Item interface {
	Create(ctx context.Context, itemType entities.ItemType, amount float64, category string, occurredAt time.Time, note string) (*entities.Item, error)
	Update(ctx context.Context, id uuid.UUID, itemType entities.ItemType, amount float64, category string, occurredAt time.Time, note string) (*entities.Item, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Get(ctx context.Context, id uuid.UUID) (*entities.Item, error)
	List(ctx context.Context, filter entities.ListFilter) ([]*entities.Item, error)
}
