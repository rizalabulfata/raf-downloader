package telegramusers

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

type WebhookStatus struct {
	Configured     bool   `json:"configured"`
	WebhookURL     string `json:"webhook_url"`
	RemoteURL      string `json:"remote_url"`
	PendingUpdates int    `json:"pending_updates"`
	LastError      string `json:"last_error"`
}

type SetupHelper struct {
	WebhookEndpoint      string `json:"webhook_endpoint"`
	TokenConfigured      bool   `json:"token_configured"`
	SecretConfigured     bool   `json:"secret_configured"`
	WebhookURLConfigured bool   `json:"webhook_url_configured"`
}

type UpdateTelegramUser struct {
	IsAllowed  bool `json:"is_allowed"`
	DailyQuota int  `json:"daily_quota"`
}

func (f *UpdateTelegramUser) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DailyQuota, rule.Between(0, 500)),
	)
}

func Index(r *web.Request) *web.Response {
	users, err := model.Query[models.TelegramUser]().
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	users.WithQueryString()

	svc := services.From(r)
	status := WebhookStatus{
		Configured: svc.Telegram.Configured(),
		WebhookURL: svc.Config.TelegramWebhookURL,
	}

	if svc.Telegram.Configured() {
		ctx, cancel := context.WithTimeout(r, 2*time.Second)
		defer cancel()
		info, err := svc.Telegram.GetWebhookInfo(ctx)
		if err != nil {
			status.LastError = err.Error()
		} else {
			status.RemoteURL = info.URL
			status.PendingUpdates = info.PendingUpdateCount
			status.LastError = info.LastErrorMessage
		}
	}

	appURL := strings.TrimRight(config.From(r).App.URL, "/")

	return inertia.Render("Admin/Telegram/Index", inertia.Props{
		"users":    users,
		"webhook":  status,
		"commands": actions.EffectiveTelegramCommands(r),
		"setup": SetupHelper{
			WebhookEndpoint:      appURL + "/api/telegram/webhook",
			TokenConfigured:      svc.Config.TelegramBotToken != "",
			SecretConfigured:     svc.Config.TelegramWebhookSecret != "",
			WebhookURLConfigured: svc.Config.TelegramWebhookURL != "",
		},
	})
}

func Update(r *web.Request) *web.Response {
	tgUser, err := model.FromRoute[models.TelegramUser](r, "telegramUser")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdateTelegramUser]()
	if err != nil {
		return web.Fail(err)
	}

	tgUser.IsAllowed = form.IsAllowed
	tgUser.DailyQuota = form.DailyQuota

	if err := model.Save(r, &tgUser); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Telegram user updated.")

	return web.Back()
}
