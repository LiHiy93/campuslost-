package telegram

import (
	"context"
	"log/slog"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	api    *tgbotapi.BotAPI
	appURL string
}

func NewBot(token, appURL string) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	slog.Info("telegram bot authorized", "username", api.Self.UserName)
	return &Bot{api: api, appURL: appURL}, nil
}

func (b *Bot) API() *tgbotapi.BotAPI {
	return b.api
}

func (b *Bot) Start(ctx context.Context) {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	for {
		select {
		case <-ctx.Done():
			b.api.StopReceivingUpdates()
			return
		case update, ok := <-updates:
			if !ok {
				return
			}
			if update.Message != nil && update.Message.IsCommand() && update.Message.Command() == "start" {
				b.handleStart(update.Message)
			}
		}
	}
}

func (b *Bot) handleStart(msg *tgbotapi.Message) {
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonURL("Открыть CampusLost", b.appURL),
		),
	)

	reply := tgbotapi.NewMessage(msg.Chat.ID,
		"Добро пожаловать в CampusLost! 👋\n\nПотерял вещь или нашёл чужую? Создай объявление — система автоматически найдёт совпадения.",
	)
	reply.ReplyMarkup = keyboard

	if _, err := b.api.Send(reply); err != nil {
		slog.Error("failed to send start message", "error", err)
	}
}
