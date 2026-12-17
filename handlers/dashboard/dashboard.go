package dashboard

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type Metrics struct {
	Downloads24h int64 `json:"downloads_24h"`
	ActiveQueue  int64 `json:"active_queue"`
	SuccessRate  int   `json:"success_rate"`
	StorageBytes int64 `json:"storage_bytes"`
}

type TelegramSummary struct {
	BotConfigured bool   `json:"bot_configured"`
	WebhookURL    string `json:"webhook_url"`
	ApprovedUsers int64  `json:"approved_users"`
	TotalUsers    int64  `json:"total_users"`
}

type AttentionSummary struct {
	Failed24h    int64  `json:"failed_24h"`
	StuckQueue   int64  `json:"stuck_queue"`
	WebhookError string `json:"webhook_error"`
}

func Index(r *web.Request) *web.Response {
	since := date.Now(r).Add(-24 * time.Hour)

	downloads24h, err := db.Table("downloads").
		WhereNull("deleted_at").
		Where("created_at", ">=", since).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	activeQueue, err := db.Table("downloads").
		WhereNull("deleted_at").
		WhereIn("status", []string{models.StatusQueued, models.StatusProcessing}).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	completed24h, err := db.Table("downloads").
		WhereNull("deleted_at").
		Where("created_at", ">=", since).
		WhereEq("status", models.StatusCompleted).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	failed24h, err := db.Table("downloads").
		WhereNull("deleted_at").
		Where("created_at", ">=", since).
		WhereEq("status", models.StatusFailed).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	successRate := 100
	if finished := completed24h + failed24h; finished > 0 {
		successRate = int((completed24h * 100) / finished)
	}

	storageSum, err := db.Table("downloads").
		WhereNull("deleted_at").
		WhereNotNull("file_path").
		WhereNotNull("file_size_bytes").
		Sum[*int64](r, "file_size_bytes")
	if err != nil {
		return web.Fail(err)
	}

	var storageBytes int64
	if storageSum != nil {
		storageBytes = *storageSum
	}

	platforms, err := model.Query[models.Platform]().
		WhereEq("enabled", true).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recentDownloads, err := model.Query[models.Download]().
		With("user", "telegram_user").
		WhereNull("deleted_at").
		Latest("created_at").
		OrderByDesc("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	approvedUsers, err := db.Table("telegram_users").WhereEq("is_allowed", true).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	totalUsers, err := db.Table("telegram_users").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)

	attention := inertia.Defer(func(ctx context.Context) (AttentionSummary, error) {
		stuckCutoff := date.Now(ctx).Add(-10 * time.Minute)
		stuckQueue, err := db.Table("downloads").
			WhereNull("deleted_at").
			WhereEq("status", models.StatusProcessing).
			Where("started_at", "<", stuckCutoff).
			Count(ctx)
		if err != nil {
			return AttentionSummary{}, err
		}

		webhookError := ""
		if svc.Telegram.Configured() {
			tgCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			defer cancel()
			if info, infoErr := svc.Telegram.GetWebhookInfo(tgCtx); infoErr != nil {
				webhookError = infoErr.Error()
			} else if info.LastErrorMessage != "" {
				webhookError = info.LastErrorMessage
			}
		}

		return AttentionSummary{
			Failed24h:    int64(failed24h),
			StuckQueue:   int64(stuckQueue),
			WebhookError: webhookError,
		}, nil
	})

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"metrics": Metrics{
			Downloads24h: int64(downloads24h),
			ActiveQueue:  int64(activeQueue),
			SuccessRate:  successRate,
			StorageBytes: storageBytes,
		},
		"attention":       attention,
		"platforms":       platforms,
		"recentDownloads": recentDownloads,
		"telegram": TelegramSummary{
			BotConfigured: svc.Telegram.Configured(),
			WebhookURL:    svc.Config.TelegramWebhookURL,
			ApprovedUsers: int64(approvedUsers),
			TotalUsers:    int64(totalUsers),
		},
	})
}
