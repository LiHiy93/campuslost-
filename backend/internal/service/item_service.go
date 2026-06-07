package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"campuslost/internal/domain"
	"campuslost/internal/kafka"
	"campuslost/internal/repository"
)

type CreateItemInput struct {
	UserID      string
	Type        domain.ItemType
	Category    string
	Title       string
	Description string
	Location    string
	EventTime   time.Time
	PhotoFileID *string
}

type ItemService struct {
	repo     repository.ItemRepository
	producer kafka.EventProducer
}

func NewItemService(repo repository.ItemRepository, producer kafka.EventProducer) *ItemService {
	return &ItemService{repo: repo, producer: producer}
}

func (s *ItemService) Create(ctx context.Context, input CreateItemInput) (*domain.Item, error) {
	if input.Type != domain.ItemTypeLost && input.Type != domain.ItemTypeFound {
		return nil, fmt.Errorf("invalid item type: %s", input.Type)
	}

	item := &domain.Item{
		UserID:      input.UserID,
		Type:        input.Type,
		Category:    input.Category,
		Title:       input.Title,
		Description: input.Description,
		Location:    input.Location,
		EventTime:   input.EventTime,
		PhotoFileID: input.PhotoFileID,
	}

	if err := s.repo.Create(ctx, item); err != nil {
		return nil, fmt.Errorf("create item: %w", err)
	}

	slog.Info("item created", "id", item.ID, "type", item.Type, "user_id", item.UserID)

	eventType := domain.EventItemLostReported
	if input.Type == domain.ItemTypeFound {
		eventType = domain.EventItemFoundReported
	}

	event := domain.ItemEvent{
		EventID:    uuid.New().String(),
		EventType:  eventType,
		ItemID:     item.ID,
		UserID:     item.UserID,
		OccurredAt: time.Now(),
	}

	if err := s.producer.Publish(ctx, domain.TopicItems, event); err != nil {
		slog.Error("failed to publish item event", "item_id", item.ID, "error", err)
		// Не возвращаем ошибку: item уже сохранён, Kafka — асинхронная обработка
	} else {
		slog.Info("kafka event published", "event_type", eventType, "item_id", item.ID)
	}

	return item, nil
}

func (s *ItemService) GetByID(ctx context.Context, id string) (*domain.Item, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ItemService) List(ctx context.Context, limit, offset int) ([]domain.Item, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	return s.repo.List(ctx, limit, offset)
}

func (s *ItemService) ListByUserID(ctx context.Context, userID string) ([]domain.Item, error) {
	return s.repo.ListByUserID(ctx, userID)
}

func (s *ItemService) UpdateStatus(ctx context.Context, id, userID string, status domain.ItemStatus) error {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if item.UserID != userID {
		return ErrForbidden
	}
	validStatuses := map[domain.ItemStatus]bool{
		domain.ItemStatusReturned: true,
		domain.ItemStatusExpired:  true,
	}
	if !validStatuses[status] {
		return fmt.Errorf("invalid status transition to: %s", status)
	}
	if err := s.repo.UpdateStatus(ctx, id, status); err != nil {
		return err
	}
	slog.Info("item status updated", "id", id, "status", status)
	return nil
}

var ErrForbidden = errors.New("forbidden")
