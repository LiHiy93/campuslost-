package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"

	"campuslost/internal/domain"
	"campuslost/internal/matching"
	kafkapkg "campuslost/internal/kafka"
	"campuslost/internal/repository"
	"campuslost/internal/telegram"
)

type MatchingWorker struct {
	consumer    *kafka.Reader
	itemRepo    repository.ItemRepository
	matchRepo   repository.MatchRepository
	userRepo    repository.UserRepository
	auditRepo   repository.AuditRepository
	producer    kafkapkg.EventProducer
	notifier    *telegram.NotificationSender
}

func NewMatchingWorker(
	consumer *kafka.Reader,
	itemRepo repository.ItemRepository,
	matchRepo repository.MatchRepository,
	userRepo repository.UserRepository,
	auditRepo repository.AuditRepository,
	producer kafkapkg.EventProducer,
	notifier *telegram.NotificationSender,
) *MatchingWorker {
	return &MatchingWorker{
		consumer:  consumer,
		itemRepo:  itemRepo,
		matchRepo: matchRepo,
		userRepo:  userRepo,
		auditRepo: auditRepo,
		producer:  producer,
		notifier:  notifier,
	}
}

func (w *MatchingWorker) Run(ctx context.Context) {
	slog.Info("matching worker started")
	for {
		msg, err := w.consumer.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			slog.Error("matching worker: fetch message error", "error", err)
			continue
		}

		slog.Info("kafka event consumed", "topic", msg.Topic, "offset", msg.Offset)

		if err := w.processMessage(ctx, msg); err != nil {
			slog.Error("matching worker: process error", "error", err)
		}

		if err := w.consumer.CommitMessages(ctx, msg); err != nil {
			slog.Error("matching worker: commit error", "error", err)
		}
	}
}

func (w *MatchingWorker) processMessage(ctx context.Context, msg kafka.Message) error {
	var event domain.ItemEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return err
	}

	if event.EventType != domain.EventItemLostReported && event.EventType != domain.EventItemFoundReported {
		return nil
	}

	item, err := w.itemRepo.GetByID(ctx, event.ItemID)
	if err != nil {
		return err
	}

	// Ищем кандидатов противоположного типа
	candidateType := domain.ItemTypeFound
	if item.Type == domain.ItemTypeFound {
		candidateType = domain.ItemTypeLost
	}

	candidates, err := w.itemRepo.ListActiveByType(ctx, candidateType)
	if err != nil {
		return err
	}

	for _, candidate := range candidates {
		lost, found := item, &candidate
		if item.Type == domain.ItemTypeFound {
			lost, found = &candidate, item
		}

		// Не дублируем match
		exists, err := w.matchRepo.ExistsByItems(ctx, lost.ID, found.ID)
		if err != nil || exists {
			continue
		}

		score := matching.CalculateScore(lost, found)
		if score < matching.MinScore {
			continue
		}

		match := &domain.Match{
			LostItemID:  lost.ID,
			FoundItemID: found.ID,
			Score:       score,
		}
		if err := w.matchRepo.Create(ctx, match); err != nil {
			slog.Error("failed to create match", "error", err)
			continue
		}

		slog.Info("match created", "match_id", match.ID, "score", score)

		matchEvent := domain.MatchEvent{
			EventID:     uuid.New().String(),
			EventType:   domain.EventMatchDetected,
			MatchID:     match.ID,
			LostItemID:  match.LostItemID,
			FoundItemID: match.FoundItemID,
			Score:       match.Score,
			OccurredAt:  time.Now(),
		}
		if err := w.producer.Publish(ctx, domain.TopicMatches, matchEvent); err != nil {
			slog.Error("failed to publish match event", "error", err)
		}

		w.sendMatchNotifications(ctx, match, lost, found)
	}
	return nil
}

func (w *MatchingWorker) sendMatchNotifications(ctx context.Context, match *domain.Match, lostItem, foundItem *domain.Item) {
	if w.notifier == nil {
		return
	}
	lostOwner, err := w.userRepo.GetByID(ctx, lostItem.UserID)
	if err == nil {
		w.notifier.NotifyMatch(lostOwner.TelegramID, match, lostItem, foundItem)
	}

	foundOwner, err := w.userRepo.GetByID(ctx, foundItem.UserID)
	if err == nil && foundOwner.ID != lostOwner.ID {
		w.notifier.NotifyMatch(foundOwner.TelegramID, match, lostItem, foundItem)
	}
}
