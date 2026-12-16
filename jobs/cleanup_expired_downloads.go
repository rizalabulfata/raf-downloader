package jobs

import (
	"context"
	"errors"
	"os"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type CleanupExpiredDownloads struct{}

func (CleanupExpiredDownloads) JobName() string {
	return "downloads.cleanup_expired"
}

func (CleanupExpiredDownloads) Handle(ctx context.Context) error {
	now := date.Now(ctx)

	expired, err := model.Query[models.Download]().
		WhereNotNull("file_path").
		Where("expires_at", "<", now).
		Get(ctx)
	if err != nil {
		return err
	}

	for _, item := range expired {
		if item.FilePath != nil && *item.FilePath != "" {
			if err := os.Remove(*item.FilePath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		if item.ThumbnailPath != nil && *item.ThumbnailPath != "" {
			if err := os.Remove(*item.ThumbnailPath); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}

		if _, err := db.Table("downloads").
			WhereEq("id", item.ID).
			Update(ctx, db.Values{
				"file_path":      nil,
				"thumbnail_path": nil,
				"updated_at":     now,
			}); err != nil {
			return err
		}
	}

	cutoff := now.Add(-7 * 24 * time.Hour)
	if _, err := db.Table("telegram_updates").
		Where("created_at", "<", cutoff).
		Delete(ctx); err != nil {
		return err
	}

	return nil
}
