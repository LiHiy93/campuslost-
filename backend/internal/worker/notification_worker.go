package worker

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"

	"github.com/segmentio/kafka-go"

	"campuslost/internal/domain"
	"campuslost/internal/repository"
	"campuslost/internal/telegram"
)

type NotificationWorker struct {
	consumer  *kafka.Reader
	matchRepo repository.MatchRepository
	itemRepo  repository.ItemRepository
	userRepo  repository.UserRepository
	notifier  *telegram.NotificationSender
}

func NewNotificationWorker(
	consumer *kafka.Reader,
	matchRepo repository.MatchRepository,
	itemRepo repository.ItemRepository,
	userRepo repository.UserRepository,
	notifier *telegram.NotificationSender,
) *NotificationWorker {
	return &NotificationWorker{
		consumer:  consumer,
		matchRepo: matchRepo,
		itemRepo:  itemRepo,
		userRepo:  userRepo,
		notifier:  notifier,
	}
}

func (w *NotificationWorker) Run(ctx context.Context) {
	slog.Info("notification worker started")
	for {
		msg, err := w.consumer.FetchMessage(ctx)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			slog.Error("notification worker: fetch error", "error", err)
			continue
		}

		if err := w.processMessage(ctx, msg); err != nil {
			slog.Error("notification worker: process error", "error", err)
		}
		w.consumer.CommitMessages(ctx, msg)
	}
}

func (w *NotificationWorker) processMessage(ctx context.Context, msg kafka.Message) error {
	var event domain.ClaimEvent
	if err := json.Unmarshal(msg.Value, &event); err != nil {
		return err
	}
	if event.EventType != domain.EventClaimCreated {
		return nil
	}

	claim, err := w.matchRepo.GetByID(ctx, event.MatchID)
	if err != nil {
		return err
	}

	lostItem, err := w.itemRepo.GetByID(ctx, claim.LostItemID)
	if err != nil {
		return err
	}

	owner, err := w.userRepo.GetByID(ctx, lostItem.UserID)
	if err != nil {
		return err
	}

	if w.notifier == nil {
		return nil
	}
	claimRecord := &domain.Claim{ID: event.ClaimID, MatchID: event.MatchID}
	w.notifier.NotifyClaim(owner.TelegramID, claimRecord, lostItem)
	return nil
}
