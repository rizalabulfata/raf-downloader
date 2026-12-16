package jobs

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/urls"

	"app/models"
	"app/services"
)

const telegramMaxVideoBytes = 50 * 1024 * 1024

type DeliverTelegramDownload struct {
	DownloadID int64 `json:"download_id"`
}

func (DeliverTelegramDownload) JobName() string {
	return "telegram.deliver_download"
}

func (DeliverTelegramDownload) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, 30 * time.Second},
		Timeout: 2 * time.Minute,
	}
}

func (j DeliverTelegramDownload) Handle(ctx context.Context) error {
	download, err := model.Find[models.Download](ctx, j.DownloadID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}

	if download.RequestedVia != models.SourceTelegram || download.TelegramChatID == nil || download.DeliveredAt != nil {
		return nil
	}

	if download.TelegramUserID == nil {
		return nil
	}
	tgUser, err := model.Find[models.TelegramUser](ctx, *download.TelegramUserID)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && !tgUser.IsAllowed) {
		return nil
	}
	if err != nil {
		return err
	}

	tg := services.From(ctx).Telegram
	chatID := *download.TelegramChatID

	if download.Status == models.StatusFailed {
		msg := fmt.Sprintf("Download #%d failed.", download.ID)
		if download.ErrorMessage != nil && *download.ErrorMessage != "" {
			msg = fmt.Sprintf("Download #%d failed: %s", download.ID, *download.ErrorMessage)
		}
		if err := sendOrEditTelegramNotice(ctx, tg, chatID, download.TelegramMessageID, msg); err != nil {
			return recordDeliveryError(ctx, &download, err)
		}
		return markDelivered(ctx, &download)
	}

	if download.Status != models.StatusCompleted || download.FilePath == nil || *download.FilePath == "" {
		return nil
	}

	sizeBytes := int64(0)
	if download.FileSizeBytes != nil {
		sizeBytes = *download.FileSizeBytes
	}

	if sizeBytes <= telegramMaxVideoBytes {
		caption := fmt.Sprintf("#%d (%s)", download.ID, download.PlatformSlug)
		if download.Title != nil && *download.Title != "" {
			caption = *download.Title
		}

		if err := tg.SendVideo(ctx, chatID, *download.FilePath, caption); err != nil {
			return recordDeliveryError(ctx, &download, err)
		}
		if download.TelegramMessageID != nil {
			_ = tg.DeleteMessage(ctx, chatID, *download.TelegramMessageID)
		}

		return markDelivered(ctx, &download)
	}

	fallbackEnabled, err := models.GetBoolSetting(ctx, models.SettingTelegramFallbackEnabled, true)
	if err != nil {
		fallbackEnabled = true
	}

	if !fallbackEnabled {
		msg := fmt.Sprintf("Download #%d exceeds Telegram's 50 MB upload limit.", download.ID)
		if err := sendOrEditTelegramNotice(ctx, tg, chatID, download.TelegramMessageID, msg); err != nil {
			return recordDeliveryError(ctx, &download, err)
		}
		return markDelivered(ctx, &download)
	}

	expiresAt := date.Now(ctx).Add(24 * time.Hour)
	if download.ExpiresAt != nil {
		expiresAt = *download.ExpiresAt
	}

	signedURL, err := urls.TemporarySignedRouteUntil(ctx, "files.show", expiresAt, "download", download.ID)
	if err != nil {
		return recordDeliveryError(ctx, &download, err)
	}

	msg := fmt.Sprintf("Download #%d is ready (over 50 MB):\n%s", download.ID, signedURL)
	if err := sendOrEditTelegramNotice(ctx, tg, chatID, download.TelegramMessageID, msg); err != nil {
		return recordDeliveryError(ctx, &download, err)
	}

	return markDelivered(ctx, &download)
}

func sendOrEditTelegramNotice(ctx context.Context, tg interface {
	SendMessage(context.Context, int64, string) (int64, error)
	EditMessageText(context.Context, int64, int64, string) error
}, chatID int64, messageID *int64, text string) error {
	if messageID != nil && *messageID > 0 {
		if err := tg.EditMessageText(ctx, chatID, *messageID, text); err == nil {
			return nil
		}
	}

	_, err := tg.SendMessage(ctx, chatID, text)
	return err
}

func recordDeliveryError(ctx context.Context, download *models.Download, err error) error {
	msg := err.Error()
	download.DeliveryError = &msg
	_ = model.Save(ctx, download)
	return err
}

func markDelivered(ctx context.Context, download *models.Download) error {
	now := date.Now(ctx)
	download.DeliveredAt = &now
	download.DeliveryError = nil
	return model.Save(ctx, download)
}
