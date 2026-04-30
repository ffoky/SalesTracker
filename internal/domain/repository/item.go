package repository

//go:generate mockgen -source=item.go -destination=../mocks/mock_item_repository.go -package=mocks

import (
	"context"

	"github.com/google/uuid"

	"SalesTracker/internal/domain/entities"
)

type ItemRepository interface {
	Create(ctx context.Context, item *entities.Item) error
	Update(ctx context.Context, item *entities.Item) error
	Delete(ctx context.Context, id uuid.UUID) error
	FindByID(ctx context.Context, id uuid.UUID) (*entities.Item, error)
	List(ctx context.Context, filter entities.ListFilter) ([]*entities.Item, error)
	Summary(ctx context.Context, filter entities.Filter) (*entities.Summary, error)
	Grouped(ctx context.Context, filter entities.Filter, groupBy entities.GroupBy) ([]*entities.Bucket, error)
}
