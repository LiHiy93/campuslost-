package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"campuslost/internal/domain"
	"campuslost/internal/kafka"
	"campuslost/internal/repository"
)

type CreateClaimInput struct {
	MatchID    string
	ClaimantID string
	Message    string
}

type ClaimService struct {
	repo      repository.ClaimRepository
	matchRepo repository.MatchRepository
	producer  kafka.EventProducer
}

func NewClaimService(repo repository.ClaimRepository, matchRepo repository.MatchRepository, producer kafka.EventProducer) *ClaimService {
	return &ClaimService{repo: repo, matchRepo: matchRepo, producer: producer}
}

func (s *ClaimService) Create(ctx context.Context, input CreateClaimInput) (*domain.Claim, error) {
	if _, err := s.matchRepo.GetByID(ctx, input.MatchID); err != nil {
		return nil, fmt.Errorf("match not found: %w", err)
	}

	claim := &domain.Claim{
		MatchID:    input.MatchID,
		ClaimantID: input.ClaimantID,
		Message:    input.Message,
	}

	if err := s.repo.Create(ctx, claim); err != nil {
		return nil, fmt.Errorf("create claim: %w", err)
	}

	slog.Info("claim created", "id", claim.ID, "match_id", claim.MatchID)

	event := domain.ClaimEvent{
		EventID:    uuid.New().String(),
		EventType:  domain.EventClaimCreated,
		ClaimID:    claim.ID,
		MatchID:    claim.MatchID,
		ClaimantID: claim.ClaimantID,
		OccurredAt: time.Now(),
	}
	if err := s.producer.Publish(ctx, domain.TopicClaims, event); err != nil {
		slog.Error("failed to publish claim event", "claim_id", claim.ID, "error", err)
	}

	return claim, nil
}

func (s *ClaimService) ListByClaimantID(ctx context.Context, claimantID string) ([]domain.Claim, error) {
	return s.repo.ListByClaimantID(ctx, claimantID)
}

func (s *ClaimService) UpdateStatus(ctx context.Context, id, userID string, status domain.ClaimStatus) error {
	claim, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if claim.ClaimantID != userID {
		return ErrForbidden
	}
	return s.repo.UpdateStatus(ctx, id, status)
}
