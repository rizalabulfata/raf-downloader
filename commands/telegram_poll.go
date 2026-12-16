package commands

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/console"

	"app/actions"
	"app/services"
	"app/support/telegram"
)

type TelegramPoll struct{}

func (*TelegramPoll) Name() string { return "telegram:poll" }
func (*TelegramPoll) Description() string {
	return "Poll Telegram Bot API updates for local development"
}

func (*TelegramPoll) Run(ctx context.Context, c *console.Console) error {
	tg := services.From(ctx).Telegram
	if !tg.Configured() {
		return errors.New("TELEGRAM_BOT_TOKEN is not configured")
	}

	_ = tg.SetMyCommands(ctx, telegram.BuildBotCommands(actions.EffectiveTelegramCommands(ctx)))
	c.Info("Listening for Telegram updates...")

	var offset int64
	for {
		if ctx.Err() != nil {
			return nil
		}

		updates, err := tg.GetUpdates(ctx, offset, 30)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.Warnf("getUpdates failed: %v", err)
			time.Sleep(3 * time.Second)
			continue
		}

		for _, update := range updates {
			if update.UpdateID >= offset {
				offset = update.UpdateID + 1
			}
			if err := actions.HandleTelegramUpdate(ctx, update); err != nil {
				c.Warnf("handle update %d: %v", update.UpdateID, err)
			}
		}
	}
}
