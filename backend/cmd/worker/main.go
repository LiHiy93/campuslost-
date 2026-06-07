package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"

	"campuslost/internal/config"
	"campuslost/internal/domain"
	kafkapkg "campuslost/internal/kafka"
	"campuslost/internal/repository"
	"campuslost/internal/telegram"
	"campuslost/internal/worker"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to create postgres pool", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		slog.Error("failed to ping postgres", "error", err)
		os.Exit(1)
	}
	slog.Info("worker connected to postgres")

	var notifier *telegram.NotificationSender
	if cfg.TelegramBotToken != "" {
		botAPI, err := tgbotapi.NewBotAPI(cfg.TelegramBotToken)
		if err != nil {
			slog.Warn("telegram bot disabled (invalid token), notifications will be skipped", "error", err)
		} else {
			notifier = telegram.NewNotificationSender(botAPI)
		}
	} else {
		slog.Warn("TELEGRAM_BOT_TOKEN not set, notifications disabled")
	}

	producer := kafkapkg.NewProducer(cfg.KafkaBroker)
	defer producer.Close()

	userRepo := repository.NewUserRepository(pool)
	itemRepo := repository.NewItemRepository(pool)
	matchRepo := repository.NewMatchRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)

	itemsConsumer := kafkapkg.NewConsumer(cfg.KafkaBroker, domain.TopicItems, "campuslost-matching-worker")
	claimsConsumer := kafkapkg.NewConsumer(cfg.KafkaBroker, domain.TopicClaims, "campuslost-notification-worker")

	ctx, cancel := context.WithCancel(context.Background())

	matchingWorker := worker.NewMatchingWorker(
		itemsConsumer, itemRepo, matchRepo, userRepo, auditRepo, producer, notifier,
	)
	notificationWorker := worker.NewNotificationWorker(
		claimsConsumer, matchRepo, itemRepo, userRepo, notifier,
	)

	go matchingWorker.Run(ctx)
	go notificationWorker.Run(ctx)

	slog.Info("worker started, consuming events", "broker", cfg.KafkaBroker)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("worker shutting down...")
	cancel()
	itemsConsumer.Close()
	claimsConsumer.Close()
	slog.Info("worker stopped")
}
