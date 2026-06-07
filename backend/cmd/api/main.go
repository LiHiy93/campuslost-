package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"campuslost/internal/config"
	"campuslost/internal/db"
	"campuslost/internal/handler"
	"campuslost/internal/kafka"
	"campuslost/internal/repository"
	"campuslost/internal/service"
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
	slog.Info("connected to postgres")

	if err := db.RunMigrations(context.Background(), pool); err != nil {
		slog.Error("migrations failed", "error", err)
		os.Exit(1)
	}

	producer := kafka.NewProducer(cfg.KafkaBroker)
	defer producer.Close()

	userRepo := repository.NewUserRepository(pool)
	itemRepo := repository.NewItemRepository(pool)
	matchRepo := repository.NewMatchRepository(pool)
	claimRepo := repository.NewClaimRepository(pool)

	userSvc := service.NewUserService(userRepo)
	itemSvc := service.NewItemService(itemRepo, producer)
	matchSvc := service.NewMatchService(matchRepo)
	claimSvc := service.NewClaimService(claimRepo, matchRepo, producer)

	h := handler.Handlers{
		User:  handler.NewUserHandler(),
		Item:  handler.NewItemHandler(itemSvc),
		Match: handler.NewMatchHandler(matchSvc),
		Claim: handler.NewClaimHandler(claimSvc),
	}

	router := handler.NewRouter(h, userSvc, cfg.DebugMode)

	server := &http.Server{
		Addr:         ":" + cfg.HTTPPort,
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("API server started", "port", cfg.HTTPPort, "debug_mode", cfg.DebugMode)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	server.Shutdown(ctx)
	slog.Info("stopped")
}
