package telegram

import (
	"context"
	"log/slog"

	"github.com/Xlussov/dmkt-bot-tg/pkg/config"
	"github.com/mymmrac/telego"
)

type Telegram struct {
	ctx    context.Context
	cancel context.CancelFunc
	bot    *telego.Bot
	cfg    *config.Config
	log    *slog.Logger
}

func NewTelegramClient(parent context.Context, cfg *config.Config, log *slog.Logger) (*Telegram, error) {
	ctx, cancel := context.WithCancel(parent)

	bot, err := telego.NewBot(cfg.Telegram.BotToken, telego.WithDefaultDebugLogger())
	if err != nil {
		cancel()
		return nil, err
	}

	return &Telegram{
		ctx:    ctx,
		cancel: cancel,
		bot:    bot,
		cfg:    cfg,
		log:    log,
	}, nil
}

func (tg *Telegram) Start() {
	updates, _ := tg.bot.UpdatesViaLongPolling(tg.ctx, nil)
	for update := range updates {
		go tg.handleUpdate(update)
	}
}

func (tg *Telegram) Stop() {
	tg.log.Info("Stopping Telegram bot... cancel context")
	if tg.cancel != nil {
		tg.cancel()
	}
}
