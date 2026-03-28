// Command inviter-migrate creates indexes and seeds invitations; run once per environment or before API startup.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"inviter/internal/config"
	"inviter/internal/repository"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", slog.Any("err", err))
		os.Exit(1)
	}

	repo, err := repository.Connect(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		slog.Error("mongo connect", slog.Any("err", err))
		os.Exit(1)
	}
	defer func() {
		shutdownCtx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = repo.Close(shutdownCtx)
	}()

	if err := repo.EnsureIndexes(ctx); err != nil {
		slog.Error("ensure indexes", slog.Any("err", err))
		os.Exit(1)
	}
	if err := repo.SeedInvitations(ctx); err != nil {
		slog.Error("seed", slog.Any("err", err))
		os.Exit(1)
	}
	slog.Info("migrate completed", slog.String("db", cfg.MongoDB))
}
