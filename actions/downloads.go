package actions

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/jobs"
	"app/models"
	"app/services"
	"app/support/downloader"
)

var (
	ErrPlatformDisabled = errors.New("platform is currently disabled")
	ErrQuotaExceeded    = errors.New("daily download quota exceeded")
	ErrNotRetryable     = errors.New("only failed downloads can be retried")
)

type QueueDownloadParams struct {
	UserID         *int64
	TelegramUserID *int64
	TelegramChatID *int64
	PlatformSlug   string
	SourceURL      string
	RequestedVia   string
	Quality        string
}

type QuotaStatus struct {
	Used       int        `json:"used"`
	Limit      int        `json:"limit"`
	Remaining  int        `json:"remaining"`
	NextSlotAt *time.Time `json:"next_slot_at"`
}

func UserQuotaStatus(ctx context.Context, userID int64, limit int) (QuotaStatus, error) {
	since := date.Now(ctx).Add(-24 * time.Hour)
	rows, err := model.Query[models.Download]().
		WhereEq("user_id", userID).
		Where("created_at", ">=", since).
		OrderBy("created_at").
		Get(ctx)
	if err != nil {
		return QuotaStatus{}, err
	}

	used := len(rows)
	remaining := max(0, limit-used)
	var nextSlotAt *time.Time
	if remaining == 0 && len(rows) > 0 {
		t := rows[0].CreatedAt.Add(24 * time.Hour)
		nextSlotAt = &t
	}

	return QuotaStatus{
		Used:       used,
		Limit:      limit,
		Remaining:  remaining,
		NextSlotAt: nextSlotAt,
	}, nil
}

func QueueDownload(ctx context.Context, params QueueDownloadParams) (models.Download, error) {
	parsedURL, err := downloader.ValidateURL(params.SourceURL)
	if err != nil {
		return models.Download{}, err
	}

	mgr := services.From(ctx).Downloader
	slug := params.PlatformSlug
	if slug == "" {
		ext, err := mgr.Match(parsedURL.String())
		if err != nil {
			return models.Download{}, err
		}
		slug = ext.Slug()
	} else {
		ext, ok := mgr.Extractor(slug)
		if !ok {
			return models.Download{}, downloader.ErrUnsupportedPlatform
		}
		if !ext.Matches(parsedURL.String()) {
			return models.Download{}, downloader.ErrInvalidURL
		}
	}

	platform, err := model.Query[models.Platform]().WhereEq("slug", slug).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Download{}, downloader.ErrUnsupportedPlatform
	}
	if err != nil {
		return models.Download{}, err
	}
	if !platform.Enabled {
		return models.Download{}, ErrPlatformDisabled
	}

	quality := params.Quality
	if quality == "" {
		quality = platform.MaxQuality
	}
	requestedVia := params.RequestedVia
	if requestedVia == "" {
		requestedVia = models.SourceWeb
	}

	var download models.Download
	err = db.Transaction(ctx, func(tx context.Context) error {
		if params.UserID != nil {
			user, err := model.Query[models.User]().
				WhereEq("id", *params.UserID).
				LockForUpdate().
				First(tx)
			if err != nil {
				return err
			}

			existing, err := model.Query[models.Download]().
				WhereEq("user_id", user.ID).
				WhereEq("source_url", parsedURL.String()).
				WhereIn("status", []string{models.StatusQueued, models.StatusProcessing}).
				WhereNull("deleted_at").
				First(tx)
			if err == nil {
				download = existing
				return nil
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}

			since := date.Now(tx).Add(-24 * time.Hour)
			used, err := db.Table("downloads").
				WhereEq("user_id", user.ID).
				Where("created_at", ">=", since).
				Count(tx)
			if err != nil {
				return err
			}
			if int(used) >= user.DailyQuota {
				return ErrQuotaExceeded
			}
		}

		if params.TelegramUserID != nil {
			tgUser, err := model.Query[models.TelegramUser]().
				WhereEq("id", *params.TelegramUserID).
				LockForUpdate().
				First(tx)
			if err != nil {
				return err
			}

			since := date.Now(tx).Add(-24 * time.Hour)
			used, err := db.Table("downloads").
				WhereEq("telegram_user_id", tgUser.ID).
				Where("created_at", ">=", since).
				Count(tx)
			if err != nil {
				return err
			}
			if int(used) >= tgUser.DailyQuota {
				return ErrQuotaExceeded
			}
		}

		download = models.Download{
			UserID:         params.UserID,
			TelegramUserID: params.TelegramUserID,
			TelegramChatID: params.TelegramChatID,
			PlatformSlug:   platform.Slug,
			SourceURL:      parsedURL.String(),
			Status:         models.StatusQueued,
			RequestedVia:   requestedVia,
			Quality:        quality,
			Metadata:       db.JSON[map[string]any]{V: map[string]any{}},
		}

		return model.Create(tx, &download)
	})
	if err != nil {
		return models.Download{}, err
	}

	return download, nil
}

func DispatchDownload(ctx context.Context, downloadID int64) error {
	_, err := queue.Dispatch(ctx, jobs.ProcessDownload{DownloadID: downloadID})
	return err
}

func RetryDownload(ctx context.Context, download *models.Download) error {
	if download.Status == models.StatusCompleted &&
		download.RequestedVia == models.SourceTelegram &&
		download.DeliveredAt == nil &&
		download.DeliveryError != nil {
		download.DeliveryError = nil
		if err := model.Save(ctx, download); err != nil {
			return err
		}

		_, err := queue.Dispatch(ctx, jobs.DeliverTelegramDownload{DownloadID: download.ID})
		return err
	}

	if download.Status != models.StatusFailed {
		return ErrNotRetryable
	}

	download.Status = models.StatusQueued
	download.Progress = 0
	download.ErrorMessage = nil
	download.StartedAt = nil
	download.CompletedAt = nil

	if err := model.Save(ctx, download); err != nil {
		return err
	}

	return DispatchDownload(ctx, download.ID)
}

func DeleteDownload(ctx context.Context, download *models.Download) error {
	if download.FilePath != nil && *download.FilePath != "" {
		if err := os.Remove(*download.FilePath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if download.ThumbnailPath != nil && *download.ThumbnailPath != "" {
		if err := os.Remove(*download.ThumbnailPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	now := date.Now(ctx)
	download.DeletedAt = &now
	download.FilePath = nil
	download.ThumbnailPath = nil

	return model.Save(ctx, download)
}
