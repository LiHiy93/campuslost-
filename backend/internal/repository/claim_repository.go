package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"campuslost/internal/domain"
)

type ClaimRepository interface {
	Create(ctx context.Context, claim *domain.Claim) error
	GetByID(ctx context.Context, id string) (*domain.Claim, error)
	ListByClaimantID(ctx context.Context, claimantID string) ([]domain.Claim, error)
	UpdateStatus(ctx context.Context, id string, status domain.ClaimStatus) error
}

type claimRepository struct {
	pool *pgxpool.Pool
}

func NewClaimRepository(pool *pgxpool.Pool) ClaimRepository {
	return &claimRepository{pool: pool}
}

func (r *claimRepository) Create(ctx context.Context, claim *domain.Claim) error {
	err := r.pool.QueryRow(ctx, `
		INSERT INTO claims (match_id, claimant_id, message)
		VALUES ($1::uuid, $2::uuid, $3)
		RETURNING id::text, status, created_at
	`, claim.MatchID, claim.ClaimantID, claim.Message,
	).Scan(&claim.ID, &claim.Status, &claim.CreatedAt)
	if err != nil {
		return fmt.Errorf("create claim: %w", err)
	}
	return nil
}

func (r *claimRepository) GetByID(ctx context.Context, id string) (*domain.Claim, error) {
	var c domain.Claim
	err := r.pool.QueryRow(ctx, `
		SELECT id::text, match_id::text, claimant_id::text, message, status, created_at
		FROM claims WHERE id = $1::uuid
	`, id).Scan(&c.ID, &c.MatchID, &c.ClaimantID, &c.Message, &c.Status, &c.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get claim by id: %w", err)
	}
	return &c, nil
}

func (r *claimRepository) ListByClaimantID(ctx context.Context, claimantID string) ([]domain.Claim, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id::text, match_id::text, claimant_id::text, message, status, created_at
		FROM claims WHERE claimant_id = $1::uuid ORDER BY created_at DESC
	`, claimantID)
	if err != nil {
		return nil, fmt.Errorf("list claims by claimant: %w", err)
	}
	defer rows.Close()

	var claims []domain.Claim
	for rows.Next() {
		var c domain.Claim
		if err := rows.Scan(&c.ID, &c.MatchID, &c.ClaimantID, &c.Message, &c.Status, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan claim: %w", err)
		}
		claims = append(claims, c)
	}
	return claims, rows.Err()
}

func (r *claimRepository) UpdateStatus(ctx context.Context, id string, status domain.ClaimStatus) error {
	_, err := r.pool.Exec(ctx,
		"UPDATE claims SET status = $1 WHERE id = $2::uuid", status, id,
	)
	if err != nil {
		return fmt.Errorf("update claim status: %w", err)
	}
	return nil
}
