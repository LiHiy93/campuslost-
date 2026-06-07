package service

import (
	"context"

	"campuslost/internal/domain"
	"campuslost/internal/repository"
)

type MatchService struct {
	repo repository.MatchRepository
}

func NewMatchService(repo repository.MatchRepository) *MatchService {
	return &MatchService{repo: repo}
}

func (s *MatchService) GetByID(ctx context.Context, id string) (*domain.Match, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *MatchService) ListByUserID(ctx context.Context, userID string) ([]domain.Match, error) {
	return s.repo.ListByUserID(ctx, userID)
}
