package application

import (
	"context"
	"fmt"

	"SalesTracker/internal/domain/entities"
	"SalesTracker/internal/domain/repository"
)

type AnalyticsService struct {
	items repository.ItemRepository
}

func NewAnalyticsService(items repository.ItemRepository) *AnalyticsService {
	return &AnalyticsService{items: items}
}

func (s *AnalyticsService) Summary(ctx context.Context, filter entities.Filter) (*entities.Summary, error) {
	summary, err := s.items.Summary(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("summary: %w", err)
	}
	return summary, nil
}

func (s *AnalyticsService) Grouped(ctx context.Context, filter entities.Filter, groupBy entities.GroupBy) ([]*entities.Bucket, error) {
	buckets, err := s.items.Grouped(ctx, filter, groupBy)
	if err != nil {
		return nil, fmt.Errorf("grouped: %w", err)
	}
	return buckets, nil
}
