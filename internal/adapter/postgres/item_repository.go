package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/alichtenthaler/crudia/internal/item"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ItemRepository struct {
	pool *pgxpool.Pool
}

func NewItemRepository(pool *pgxpool.Pool) *ItemRepository {
	return &ItemRepository{pool: pool}
}

func (r *ItemRepository) Create(ctx context.Context, it *item.Item) error {
	const query = `
		INSERT INTO items (id, name, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)`

	_, err := r.pool.Exec(ctx, query, it.ID, it.Name, it.Description, it.CreatedAt, it.UpdatedAt)
	if err != nil {
		return fmt.Errorf("insert item: %w", err)
	}

	return nil
}

func (r *ItemRepository) GetByID(ctx context.Context, id uuid.UUID) (*item.Item, error) {
	const query = `
		SELECT id, name, description, created_at, updated_at
		FROM items
		WHERE id = $1`

	var it item.Item
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&it.ID,
		&it.Name,
		&it.Description,
		&it.CreatedAt,
		&it.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, item.ErrNotFound
		}
		return nil, fmt.Errorf("select item: %w", err)
	}

	return &it, nil
}

func (r *ItemRepository) List(ctx context.Context) ([]item.Item, error) {
	const query = `
		SELECT id, name, description, created_at, updated_at
		FROM items
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	items := make([]item.Item, 0)
	for rows.Next() {
		var it item.Item
		if err := rows.Scan(
			&it.ID,
			&it.Name,
			&it.Description,
			&it.CreatedAt,
			&it.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, it)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate items: %w", err)
	}

	return items, nil
}

func (r *ItemRepository) Update(ctx context.Context, it *item.Item) error {
	const query = `
		UPDATE items
		SET name = $2, description = $3, updated_at = $4
		WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, it.ID, it.Name, it.Description, it.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update item: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return item.ErrNotFound
	}

	return nil
}

func (r *ItemRepository) Delete(ctx context.Context, id uuid.UUID) error {
	const query = `DELETE FROM items WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("delete item: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return item.ErrNotFound
	}

	return nil
}
