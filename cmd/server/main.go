package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/teledima-monitoring/collector-server/internal/app"
	"github.com/teledima-monitoring/collector-server/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("load configuration", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: false,
		Level:     slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	a, err := app.New(cfg.DatabaseURL)
	if err != nil {
		slog.Error("application error", "error", err)
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := a.Start(ctx); err != nil {
		slog.Error("server error", "error", err)
	}

	if err := a.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "error", err)
	}
}
