package postgres

import (
	"time"

	"github.com/google/uuid"

	"SalesTracker/internal/domain/entities"
)

type itemDTO struct {
	ID         uuid.UUID `db:"id"`
	Type       string    `db:"type"`
	Amount     float64   `db:"amount"`
	Category   string    `db:"category"`
	OccurredAt time.Time `db:"occurred_at"`
	Note       string    `db:"note"`
	CreatedAt  time.Time `db:"created_at"`
}

func (d itemDTO) toEntity() *entities.Item {
	return &entities.Item{
		ID:         d.ID,
		Type:       entities.ItemType(d.Type),
		Amount:     d.Amount,
		Category:   d.Category,
		OccurredAt: d.OccurredAt,
		Note:       d.Note,
		CreatedAt:  d.CreatedAt,
	}
}

type summaryDTO struct {
	Sum    float64 `db:"total"`
	Avg    float64 `db:"average"`
	Count  int64   `db:"cnt"`
	Median float64 `db:"median"`
	P90    float64 `db:"p90"`
}

func (d summaryDTO) toEntity() *entities.Summary {
	return &entities.Summary{
		Sum:    d.Sum,
		Avg:    d.Avg,
		Count:  d.Count,
		Median: d.Median,
		P90:    d.P90,
	}
}

type bucketDTO struct {
	Label  string  `db:"label"`
	Sum    float64 `db:"total"`
	Avg    float64 `db:"average"`
	Count  int64   `db:"cnt"`
	Median float64 `db:"median"`
	P90    float64 `db:"p90"`
}

func (d bucketDTO) toEntity() *entities.Bucket {
	return &entities.Bucket{
		Label:  d.Label,
		Sum:    d.Sum,
		Avg:    d.Avg,
		Count:  d.Count,
		Median: d.Median,
		P90:    d.P90,
	}
}
