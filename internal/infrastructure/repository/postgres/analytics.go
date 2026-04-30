package postgres

import (
	"context"
	_ "embed"
	"fmt"

	"github.com/jackc/pgx/v5"

	"SalesTracker/internal/domain/entities"
)

var (
	//go:embed sql/queries/analytics/summary.sql
	summaryQuery string

	//go:embed sql/queries/analytics/grouped.sql
	groupedQuery string
)

var groupExpressions = map[entities.GroupBy]string{
	entities.GroupByDay:      "to_char(date_trunc('day', occurred_at), 'YYYY-MM-DD')",
	entities.GroupByWeek:     "to_char(date_trunc('week', occurred_at), 'YYYY-MM-DD')",
	entities.GroupByMonth:    "to_char(date_trunc('month', occurred_at), 'YYYY-MM')",
	entities.GroupByCategory: "category",
}

func (r *ItemRepo) Summary(ctx context.Context, filter entities.Filter) (*entities.Summary, error) {
	rows, err := r.db.Query(ctx, summaryQuery,
		normalizeFrom(filter.From), normalizeTo(filter.To), filter.Type, filter.Category,
	)
	if err != nil {
		return nil, fmt.Errorf("summary: %w", err)
	}

	dto, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[summaryDTO])
	if err != nil {
		return nil, fmt.Errorf("summary: %w", err)
	}
	return dto.toEntity(), nil
}

func (r *ItemRepo) Grouped(ctx context.Context, filter entities.Filter, groupBy entities.GroupBy) ([]*entities.Bucket, error) {
	expression, ok := groupExpressions[groupBy]
	if !ok {
		return nil, entities.ErrInvalidGroupBy
	}

	query := fmt.Sprintf(groupedQuery, expression)
	rows, err := r.db.Query(ctx, query,
		normalizeFrom(filter.From), normalizeTo(filter.To), filter.Type, filter.Category,
	)
	if err != nil {
		return nil, fmt.Errorf("grouped: %w", err)
	}

	dtos, err := pgx.CollectRows(rows, pgx.RowToStructByName[bucketDTO])
	if err != nil {
		return nil, fmt.Errorf("grouped: %w", err)
	}

	buckets := make([]*entities.Bucket, len(dtos))
	for i, dto := range dtos {
		buckets[i] = dto.toEntity()
	}
	return buckets, nil
}
