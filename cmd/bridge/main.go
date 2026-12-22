package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))

	cfg, err := loadConfig()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := newApp(cfg)
	go func() {
		if err := serveOps(ctx, cfg.OpsListen, app.metrics); err != nil {
			slog.Error("ops server", "err", err)
			stop()
		}
	}()

	slog.Info("bridge starting", "destinations", len(cfg.Destinations), "ops", cfg.OpsListen)
	if err := app.run(ctx); err != nil && !errors.Is(err, context.Canceled) {
		slog.Error("bridge stopped", "err", err)
		os.Exit(1)
	}
	slog.Info("bridge shutdown complete")
}