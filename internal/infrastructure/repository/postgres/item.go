package postgres

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	pgxdriver "github.com/wb-go/wbf/dbpg/pgx-driver"

	"SalesTracker/internal/domain/entities"
)

var (
	//go:embed sql/queries/item/create.sql
	createItemQuery string

	//go:embed sql/queries/item/update.sql
	updateItemQuery string

	//go:embed sql/queries/item/delete.sql
	deleteItemQuery string

	//go:embed sql/queries/item/find_by_id.sql
	findItemByIDQuery string

	//go:embed sql/queries/item/list.sql
	listItemsQuery string
)

type ItemRepo struct {
	db *pgxdriver.Postgres
}

func NewItemRepo(db *pgxdriver.Postgres) *ItemRepo {
	return &ItemRepo{db: db}
}

func (r *ItemRepo) Create(ctx context.Context, item *entities.Item) error {
	_, err := r.db.Exec(ctx, createItemQuery,
		item.ID, string(item.Type), item.Amount, item.Category, item.OccurredAt, item.Note, item.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("create item: %w", err)
	}
	return nil
}

func (r *ItemRepo) Update(ctx context.Context, item *entities.Item) error {
	tag, err := r.db.Exec(ctx, updateItemQuery,
		item.ID, string(item.Type), item.Amount, item.Category, item.OccurredAt, item.Note,
	)
	if err != nil {
		return fmt.Errorf("update item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return entities.ErrItemNotFound
	}
	return nil
}

func (r *ItemRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.db.Exec(ctx, deleteItemQuery, id)
	if err != nil {
		return fmt.Errorf("delete item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return entities.ErrItemNotFound
	}
	return nil
}

func (r *ItemRepo) FindByID(ctx context.Context, id uuid.UUID) (*entities.Item, error) {
	rows, err := r.db.Query(ctx, findItemByIDQuery, id)
	if err != nil {
		return nil, fmt.Errorf("find item by id: %w", err)
	}

	dto, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[itemDTO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, entities.ErrItemNotFound
		}
		return nil, fmt.Errorf("find item by id: %w", err)
	}
	return dto.toEntity(), nil
}

func (r *ItemRepo) List(ctx context.Context, filter entities.ListFilter) ([]*entities.Item, error) {
	clause, err := orderClause(filter.Sort, filter.Order)
	if err != nil {
		return nil, err
	}

	query := listItemsQuery + clause + " LIMIT $5"
	rows, err := r.db.Query(ctx, query,
		normalizeFrom(filter.From), normalizeTo(filter.To), filter.Type, filter.Category, normalizeLimit(filter.Limit),
	)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}

	dtos, err := pgx.CollectRows(rows, pgx.RowToStructByName[itemDTO])
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}

	items := make([]*entities.Item, len(dtos))
	for i, dto := range dtos {
		items[i] = dto.toEntity()
	}
	return items, nil
}
