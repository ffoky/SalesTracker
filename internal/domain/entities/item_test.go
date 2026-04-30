package entities_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"SalesTracker/internal/domain/entities"
)

func TestNewItem(t *testing.T) {
	t.Parallel()

	now := time.Now()

	tests := []struct {
		name     string
		itemType entities.ItemType
		amount   float64
		category string
		occurred time.Time
		wantErr  error
	}{
		{
			name:     "valid income",
			itemType: entities.ItemIncome,
			amount:   1500,
			category: "Зарплата",
			occurred: now,
			wantErr:  nil,
		},
		{
			name:     "invalid type",
			itemType: "transfer",
			amount:   100,
			category: "Прочее",
			occurred: now,
			wantErr:  entities.ErrInvalidType,
		},
		{
			name:     "non positive amount",
			itemType: entities.ItemExpense,
			amount:   0,
			category: "Прочее",
			occurred: now,
			wantErr:  entities.ErrNegativeAmount,
		},
		{
			name:     "empty category",
			itemType: entities.ItemExpense,
			amount:   100,
			category: "",
			occurred: now,
			wantErr:  entities.ErrEmptyCategory,
		},
		{
			name:     "zero date",
			itemType: entities.ItemExpense,
			amount:   100,
			category: "Прочее",
			occurred: time.Time{},
			wantErr:  entities.ErrInvalidDate,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			item, err := entities.NewItem(tt.itemType, tt.amount, tt.category, tt.occurred, "")

			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, item)
				return
			}
			require.NoError(t, err)
			assert.InDelta(t, tt.amount, item.Amount, 0.001)
			assert.Equal(t, tt.category, item.Category)
		})
	}
}

func TestParseGroupBy(t *testing.T) {
	t.Parallel()

	for _, value := range []string{"day", "week", "month", "category"} {
		groupBy, err := entities.ParseGroupBy(value)
		require.NoError(t, err)
		assert.Equal(t, entities.GroupBy(value), groupBy)
	}

	_, err := entities.ParseGroupBy("year")
	require.ErrorIs(t, err, entities.ErrInvalidGroupBy)
}
