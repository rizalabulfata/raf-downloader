package telegramwebhooks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/services"
	"app/support/telegram"
)

func Store(r *web.Request) *web.Response {
	svc := services.From(r)
	if !svc.Telegram.Configured() {
		inertia.Flash(r, "error", "TELEGRAM_BOT_TOKEN is not configured.")
		return web.Back()
	}
	if svc.Config.TelegramWebhookURL == "" {
		inertia.Flash(r, "error", "TELEGRAM_WEBHOOK_URL is not configured.")
		return web.Back()
	}

	if err := svc.Telegram.SetWebhook(r, svc.Config.TelegramWebhookURL, svc.Config.TelegramWebhookSecret); err != nil {
		inertia.Flash(r, "error", "Failed to set webhook: "+err.Error())
		return web.Back()
	}

	if err := svc.Telegram.SetMyCommands(r, telegram.BuildBotCommands(actions.EffectiveTelegramCommands(r))); err != nil {
		inertia.Flash(r, "error", "Webhook set, but failed to update commands: "+err.Error())
		return web.Back()
	}

	inertia.Flash(r, "success", "Telegram webhook and commands synced.")

	return web.Back()
}
