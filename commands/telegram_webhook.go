package commands

import (
	"context"
	"errors"
	"flag"

	"go.laravel.com/console"

	"app/actions"
	"app/services"
	"app/support/telegram"
)

type TelegramWebhook struct {
	url string
}

func (*TelegramWebhook) Name() string { return "telegram:set-webhook" }
func (*TelegramWebhook) Description() string {
	return "Register Telegram webhook URL and bot commands"
}

func (t *TelegramWebhook) Flags(flags *flag.FlagSet) {
	flags.StringVar(&t.url, "url", "", "Override TELEGRAM_WEBHOOK_URL")
}

func (t *TelegramWebhook) Run(ctx context.Context, c *console.Console) error {
	svc := services.From(ctx)
	if !svc.Telegram.Configured() {
		return errors.New("TELEGRAM_BOT_TOKEN is not configured")
	}

	targetURL := t.url
	if targetURL == "" {
		targetURL = svc.Config.TelegramWebhookURL
	}
	if targetURL == "" {
		return errors.New("webhook URL is required via --url or TELEGRAM_WEBHOOK_URL")
	}

	if err := svc.Telegram.SetWebhook(ctx, targetURL, svc.Config.TelegramWebhookSecret); err != nil {
		return err
	}
	if err := svc.Telegram.SetMyCommands(ctx, telegram.BuildBotCommands(actions.EffectiveTelegramCommands(ctx))); err != nil {
		return err
	}

	c.Successf("Registered Telegram webhook at %s.", targetURL)
	return nil
}
