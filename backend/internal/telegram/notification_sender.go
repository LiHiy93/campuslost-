package telegram

import (
	"fmt"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"campuslost/internal/domain"
)

type NotificationSender struct {
	bot *tgbotapi.BotAPI
}

func NewNotificationSender(bot *tgbotapi.BotAPI) *NotificationSender {
	return &NotificationSender{bot: bot}
}

func (s *NotificationSender) NotifyMatch(telegramID int64, match *domain.Match, lostItem, foundItem *domain.Item) {
	text := fmt.Sprintf(
		"🔍 Найдено возможное совпадение!\n\n"+
			"Потерянная вещь: %s\n"+
			"Найденная вещь: %s\n"+
			"Совпадение: %d%%\n\n"+
			"Откройте приложение, чтобы посмотреть детали и оставить заявку.",
		lostItem.Title,
		foundItem.Title,
		match.Score,
	)

	msg := tgbotapi.NewMessage(telegramID, text)
	if _, err := s.bot.Send(msg); err != nil {
		slog.Error("failed to send match notification", "telegram_id", telegramID, "error", err)
		return
	}
	slog.Info("match notification sent", "telegram_id", telegramID, "match_id", match.ID)
}

func (s *NotificationSender) NotifyClaim(telegramID int64, claim *domain.Claim, item *domain.Item) {
	text := fmt.Sprintf(
		"📩 По вашему объявлению \"%s\" поступила заявка!\n\n"+
			"Откройте приложение, чтобы просмотреть и ответить.",
		item.Title,
	)

	msg := tgbotapi.NewMessage(telegramID, text)
	if _, err := s.bot.Send(msg); err != nil {
		slog.Error("failed to send claim notification", "telegram_id", telegramID, "error", err)
		return
	}
	slog.Info("claim notification sent", "telegram_id", telegramID, "claim_id", claim.ID)
}
