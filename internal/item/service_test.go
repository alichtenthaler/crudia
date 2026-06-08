package item_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alichtenthaler/crudia/internal/item"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestService_CreateItem(t *testing.T) {
	repo := item.NewMockRepository(t)
	repo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	svc := item.NewService(repo)

	created, err := svc.CreateItem(context.Background(), item.CreateInput{Name: "Widget"})
	require.NoError(t, err)
	require.Equal(t, "Widget", created.Name)
}

func TestService_CreateItem_InvalidInput(t *testing.T) {
	repo := item.NewMockRepository(t)
	svc := item.NewService(repo)

	_, err := svc.CreateItem(context.Background(), item.CreateInput{Name: "  "})
	require.ErrorIs(t, err, item.ErrInvalidInput)
}

func TestService_GetItem_NotFound(t *testing.T) {
	id := uuid.New()
	repo := item.NewMockRepository(t)
	repo.EXPECT().GetByID(mock.Anything, id).Return(nil, item.ErrNotFound)

	svc := item.NewService(repo)

	_, err := svc.GetItem(context.Background(), id)
	require.ErrorIs(t, err, item.ErrNotFound)
}

func TestService_UpdateItem(t *testing.T) {
	id := uuid.New()
	now := time.Now().UTC()
	existing := &item.Item{
		ID:        id,
		Name:      "Old",
		CreatedAt: now,
		UpdatedAt: now,
	}

	repo := item.NewMockRepository(t)
	repo.EXPECT().GetByID(mock.Anything, id).Return(existing, nil)
	repo.EXPECT().Update(mock.Anything, mock.MatchedBy(func(it *item.Item) bool {
		return it.ID == id && it.Name == "New" && it.Description == "desc"
	})).Return(nil)

	svc := item.NewService(repo)

	updated, err := svc.UpdateItem(context.Background(), id, item.UpdateInput{Name: "New", Description: "desc"})
	require.NoError(t, err)
	require.Equal(t, "New", updated.Name)
	require.Equal(t, "desc", updated.Description)
}

func TestService_DeleteItem(t *testing.T) {
	id := uuid.New()
	repo := item.NewMockRepository(t)
	repo.EXPECT().Delete(mock.Anything, id).Return(nil)

	svc := item.NewService(repo)

	err := svc.DeleteItem(context.Background(), id)
	require.NoError(t, err)
}

func TestService_DeleteItem_NotFound(t *testing.T) {
	id := uuid.New()
	repo := item.NewMockRepository(t)
	repo.EXPECT().Delete(mock.Anything, id).Return(item.ErrNotFound)

	svc := item.NewService(repo)

	err := svc.DeleteItem(context.Background(), id)
	require.True(t, errors.Is(err, item.ErrNotFound))
}
