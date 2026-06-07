package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"campuslost/internal/domain"
)

type ItemRepository interface {
	Create(ctx context.Context, item *domain.Item) error
	GetByID(ctx context.Context, id string) (*domain.Item, error)
	List(ctx context.Context, limit, offset int) ([]domain.Item, error)
	ListByUserID(ctx context.Context, userID string) ([]domain.Item, error)
	ListActiveByType(ctx context.Context, itemType domain.ItemType) ([]domain.Item, error)
	UpdateStatus(ctx context.Context, id string, status domain.ItemStatus) error
}

type itemRepository struct {
	pool *pgxpool.Pool
}

func NewItemRepository(pool *pgxpool.Pool) ItemRepository {
	return &itemRepository{pool: pool}
}

const itemColumns = `
	id::text, user_id::text, type, category, title, description,
	location, event_time, status, photo_file_id, created_at, updated_at
`

func scanItem(row pgx.Row) (*domain.Item, error) {
	var item domain.Item
	err := row.Scan(
		&item.ID, &item.UserID, &item.Type, &item.Category,
		&item.Title, &item.Description, &item.Location,
		&item.EventTime, &item.Status, &item.PhotoFileID,
		&item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *itemRepository) Create(ctx context.Context, item *domain.Item) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO items (user_id, type, category, title, description, location, event_time, photo_file_id)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id::text, status, created_at, updated_at
	`,
		item.UserID, item.Type, item.Category, item.Title,
		item.Description, item.Location, item.EventTime, item.PhotoFileID,
	).Scan(&item.ID, &item.Status, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create item: %w", err)
	}
	return nil
}

func (r *itemRepository) GetByID(ctx context.Context, id string) (*domain.Item, error) {
	row := r.pool.QueryRow(ctx,
		"SELECT "+itemColumns+" FROM items WHERE id = $1::uuid", id,
	)
	item, err := scanItem(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item by id: %w", err)
	}
	return item, nil
}

func (r *itemRepository) List(ctx context.Context, limit, offset int) ([]domain.Item, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT "+itemColumns+" FROM items WHERE status = 'active' ORDER BY created_at DESC LIMIT $1 OFFSET $2",
		limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()
	return collectItems(rows)
}

func (r *itemRepository) ListByUserID(ctx context.Context, userID string) ([]domain.Item, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT "+itemColumns+" FROM items WHERE user_id = $1::uuid ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list items by user: %w", err)
	}
	defer rows.Close()
	return collectItems(rows)
}

func (r *itemRepository) ListActiveByType(ctx context.Context, itemType domain.ItemType) ([]domain.Item, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT "+itemColumns+" FROM items WHERE type = $1 AND status = 'active' ORDER BY created_at DESC",
		itemType,
	)
	if err != nil {
		return nil, fmt.Errorf("list active items by type: %w", err)
	}
	defer rows.Close()
	return collectItems(rows)
}

func (r *itemRepository) UpdateStatus(ctx context.Context, id string, status domain.ItemStatus) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE items SET status = $1, updated_at = NOW() WHERE id = $2::uuid",
		status, id,
	)
	if err != nil {
		return fmt.Errorf("update item status: %w", err)
	}
	return nil
}

func collectItems(rows pgx.Rows) ([]domain.Item, error) {
	var items []domain.Item
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, *item)
	}
	return items, rows.Err()
}
