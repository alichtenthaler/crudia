package v1

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alichtenthaler/crudia/internal/item"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupRouter(repo *item.MockRepository) *gin.Engine {
	gin.SetMode(gin.TestMode)
	svc := item.NewService(repo)
	router := gin.New()
	RegisterRoutes(router.Group("/api/v1"), NewItemHandler(svc))
	return router
}

func TestItemHandler_CreateAndGet(t *testing.T) {
	repo := item.NewMockRepository(t)
	repo.EXPECT().Create(mock.Anything, mock.Anything).Return(nil).Once()
	repo.EXPECT().GetByID(mock.Anything, mock.Anything).RunAndReturn(
		func(_ context.Context, id uuid.UUID) (*item.Item, error) {
			return &item.Item{
				ID:          id,
				Name:        "Widget",
				Description: "A widget",
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			}, nil
		},
	).Once()

	router := setupRouter(repo)

	body := bytes.NewBufferString(`{"name":"Widget","description":"A widget"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/items", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)

	var created ItemResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))

	req = httptest.NewRequest(http.MethodGet, "/api/v1/items/"+created.ID.String(), nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
}

func TestItemHandler_GetNotFound(t *testing.T) {
	id := uuid.New()
	repo := item.NewMockRepository(t)
	repo.EXPECT().GetByID(mock.Anything, id).Return(nil, item.ErrNotFound)

	router := setupRouter(repo)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/items/"+id.String(), nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)
}
