package telegram

import (
	"log/slog"
	"regexp"
	"strings"

	"github.com/mymmrac/telego"
	tu "github.com/mymmrac/telego/telegoutil"
)

func (tg *Telegram) handleUpdate(update telego.Update) {
	if update.Message != nil {
		tg.handleCommand(*update.Message)
	}
}

var dmktRegex = regexp.MustCompile(`(?i)(^|[\s\pP])дмкт[\p{L}]*`)
var gunchickRegex = regexp.MustCompile(`(?i)(^|[\s\pP])гунчик[\p{L}]*`)

func (tg *Telegram) handleCommand(msg telego.Message) {
	text := msg.Text
	if text == "" {
		return
	}

	chatID := tu.ID(msg.Chat.ID) 
	if text == "макан" || text == "Макан" {
		params := tu.Message(chatID, "Хуесос")

		_, err := tg.bot.SendMessage(tg.ctx, params)
		if err != nil {
			tg.log.Error("failed to send message", slog.Any("err", err))
		}
	}

	textLower := strings.ToLower(text)
	if dmktRegex.MatchString(textLower)  {
		stickerFile := telego.InputFile{
			FileID: tg.cfg.Telegram.Sticker.FileID,
		}

		params := tu.Sticker(chatID, stickerFile)

		_, err := tg.bot.SendSticker(tg.ctx, params)
		if err != nil {
			tg.log.Error("failed to send sticker", slog.Any("err", err))
		}
	}

		if gunchickRegex.MatchString(textLower)  {
		params := tu.Message(chatID, "Хуесос")
		_, err := tg.bot.SendMessage(tg.ctx, params)
		if err != nil {
			tg.log.Error("failed to send message", slog.Any("err", err))
		}
	}
}
