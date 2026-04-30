package application_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"SalesTracker/internal/application"
	"SalesTracker/internal/domain/entities"
	"SalesTracker/internal/domain/mocks"
)

func TestItemServiceCreate(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		repo := mocks.NewMockItemRepository(ctrl)
		repo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

		svc := application.NewItemService(repo)

		item, err := svc.Create(context.Background(), entities.ItemIncome, 1500, "Зарплата", time.Now(), "")

		require.NoError(t, err)
		assert.Equal(t, entities.ItemIncome, item.Type)
		assert.InDelta(t, 1500, item.Amount, 0.001)
	})

	t.Run("validation error does not touch repo", func(t *testing.T) {
		t.Parallel()

		ctrl := gomock.NewController(t)
		repo := mocks.NewMockItemRepository(ctrl)

		svc := application.NewItemService(repo)

		_, err := svc.Create(context.Background(), entities.ItemExpense, -5, "Прочее", time.Now(), "")

		require.ErrorIs(t, err, entities.ErrNegativeAmount)
	})
}

func TestItemServiceUpdateNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mocks.NewMockItemRepository(ctrl)
	repo.EXPECT().FindByID(gomock.Any(), gomock.Any()).Return(nil, entities.ErrItemNotFound)

	svc := application.NewItemService(repo)

	_, err := svc.Update(context.Background(), uuid.New(), entities.ItemIncome, 10, "Прочее", time.Now(), "")

	require.ErrorIs(t, err, entities.ErrItemNotFound)
}

func TestItemServiceDeleteNotFound(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	repo := mocks.NewMockItemRepository(ctrl)
	repo.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(entities.ErrItemNotFound)

	svc := application.NewItemService(repo)

	err := svc.Delete(context.Background(), uuid.New())

	require.ErrorIs(t, err, entities.ErrItemNotFound)
}
