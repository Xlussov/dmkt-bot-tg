package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Xlussov/dmkt-bot-tg/internal/controller/telegram"
	"github.com/Xlussov/dmkt-bot-tg/pkg/config"
	"github.com/Xlussov/dmkt-bot-tg/pkg/logger"
)

func main() {
	cfg := config.MustLoad()
	log := logger.New(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	tg, err := telegram.NewTelegramClient(ctx, cfg, log)
	if err != nil {
		log.Error("failed to create telegram client", slog.Any("err", err))
		os.Exit(1)
	}

	go tg.Start()

	log.Info("Bot started")

	<-ctx.Done()
	log.Info("Shutdown signal received, stopping bot...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tg.Stop()

	select {
	case <-shutdownCtx.Done():
		log.Info("Bot shutdown complete")

	}
}
