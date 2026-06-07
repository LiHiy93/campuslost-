package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"campuslost/internal/domain"
)

type MatchRepository interface {
	Create(ctx context.Context, match *domain.Match) error
	GetByID(ctx context.Context, id string) (*domain.Match, error)
	ListByUserID(ctx context.Context, userID string) ([]domain.Match, error)
	ExistsByItems(ctx context.Context, lostItemID, foundItemID string) (bool, error)
	UpdateStatus(ctx context.Context, id string, status domain.MatchStatus) error
}

type matchRepository struct {
	pool *pgxpool.Pool
}

func NewMatchRepository(pool *pgxpool.Pool) MatchRepository {
	return &matchRepository{pool: pool}
}

func (r *matchRepository) Create(ctx context.Context, match *domain.Match) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO matches (lost_item_id, found_item_id, score)
		VALUES ($1::uuid, $2::uuid, $3)
		RETURNING id::text, status, created_at
	`, match.LostItemID, match.FoundItemID, match.Score,
	).Scan(&match.ID, &match.Status, &match.CreatedAt)
	if err != nil {
		return fmt.Errorf("create match: %w", err)
	}
	return nil
}

func (r *matchRepository) GetByID(ctx context.Context, id string) (*domain.Match, error) {
	var m domain.Match
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, lost_item_id::text, found_item_id::text, score, status, created_at
		FROM matches WHERE id = $1::uuid
	`, id).Scan(&m.ID, &m.LostItemID, &m.FoundItemID, &m.Score, &m.Status, &m.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get match by id: %w", err)
	}
	return &m, nil
}

func (r *matchRepository) ListByUserID(ctx context.Context, userID string) ([]domain.Match, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT m.id::text, m.lost_item_id::text, m.found_item_id::text, m.score, m.status, m.created_at
		FROM matches m
		JOIN items i ON i.id = m.lost_item_id OR i.id = m.found_item_id
		WHERE i.user_id = $1::uuid
		ORDER BY m.created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list matches by user: %w", err)
	}
	defer rows.Close()

	var matches []domain.Match
	for rows.Next() {
		var m domain.Match
		if err := rows.Scan(&m.ID, &m.LostItemID, &m.FoundItemID, &m.Score, &m.Status, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan match: %w", err)
		}
		matches = append(matches, m)
	}
	return matches, rows.Err()
}

func (r *matchRepository) ExistsByItems(ctx context.Context, lostItemID, foundItemID string) (bool, error) {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM matches
		WHERE lost_item_id = $1::uuid AND found_item_id = $2::uuid
	`, lostItemID, foundItemID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("check match exists: %w", err)
	}
	return count > 0, nil
}

func (r *matchRepository) UpdateStatus(ctx context.Context, id string, status domain.MatchStatus) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE matches SET status = $1 WHERE id = $2::uuid", status, id,
	)
	if err != nil {
		return fmt.Errorf("update match status: %w", err)
	}
	return nil
}
