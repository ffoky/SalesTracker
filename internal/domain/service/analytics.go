package service

import (
	"context"

	"SalesTracker/internal/domain/entities"
)

type Analytics interface {
	Summary(ctx context.Context, filter entities.Filter) (*entities.Summary, error)
	Grouped(ctx context.Context, filter entities.Filter, groupBy entities.GroupBy) ([]*entities.Bucket, error)
}
