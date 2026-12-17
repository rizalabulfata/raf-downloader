package jobs

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/events"
	"app/models"
	"app/services"
	"app/support/downloader"
)

type ProcessDownload struct {
	DownloadID int64 `json:"download_id"`
}

func (ProcessDownload) JobName() string {
	return "downloads.process"
}

func (ProcessDownload) JobOptions() queue.Options {
	return queue.Options{
		Tries:   1,
		Timeout: 5 * time.Minute,
	}
}

func (j ProcessDownload) Handle(ctx context.Context) error {
	now := date.Now(ctx)

	claimed, err := db.Table("downloads").
		WhereEq("id", j.DownloadID).
		WhereEq("status", models.StatusQueued).
		WhereNull("deleted_at").
		Update(ctx, db.Values{
			"status":     models.StatusProcessing,
			"progress":   0,
			"started_at": now,
			"updated_at": now,
		})
	if err != nil {
		return err
	}
	if claimed == 0 {
		return nil
	}

	download, err := model.Find[models.Download](ctx, j.DownloadID)
	if err != nil {
		return err
	}

	mgr := services.From(ctx).Downloader
	ext, ok := mgr.Extractor(download.PlatformSlug)
	if !ok {
		return markDownloadFailed(ctx, &download, fmt.Errorf("no extractor registered for %s", download.PlatformSlug))
	}

	maxSizeMB, err := models.GetIntSetting(ctx, models.SettingMaxFileSizeMB, 250)
	if err != nil {
		maxSizeMB = 250
	}
	retentionHours, err := models.GetIntSetting(ctx, models.SettingRetentionHours, 24)
	if err != nil {
		retentionHours = 24
	}

	lastPct := -1
	lastWrite := time.Time{}

	result, err := ext.Download(ctx, downloader.Request{
		DownloadID:    download.ID,
		URL:           download.SourceURL,
		Quality:       download.Quality,
		MaxFileSizeMB: maxSizeMB,
		OutputDir:     mgr.StoragePath(),
		OnProgress: func(pct int) {
			if pct < 0 {
				pct = 0
			} else if pct > 99 {
				pct = 99
			}
			now := date.Now(ctx)
			if lastPct >= 0 && pct-lastPct < 5 && now.Sub(lastWrite) < 750*time.Millisecond {
				return
			}
			if pct <= lastPct {
				return
			}
			lastPct = pct
			lastWrite = now
			_, _ = db.Table("downloads").
				WhereEq("id", download.ID).
				Update(ctx, db.Values{
					"progress":   pct,
					"updated_at": now,
				})
		},
	})
	if err != nil {
		return markDownloadFailed(ctx, &download, err)
	}

	completedAt := date.Now(ctx)
	expiresAt := completedAt.Add(time.Duration(retentionHours) * time.Hour)

	download.Status = models.StatusCompleted
	download.Progress = 100
	download.CompletedAt = &completedAt
	download.ExpiresAt = &expiresAt
	download.FilePath = &result.FilePath
	download.FileSizeBytes = &result.FileSizeBytes
	download.MimeType = &result.MimeType
	download.DurationSeconds = &result.DurationSeconds
	download.ErrorMessage = nil
	if result.CanonicalURL != "" {
		download.CanonicalURL = &result.CanonicalURL
	}
	if result.Title != "" {
		download.Title = &result.Title
	}
	if result.AuthorHandle != "" {
		download.AuthorHandle = &result.AuthorHandle
	}
	if result.ThumbnailURL != "" {
		download.ThumbnailURL = &result.ThumbnailURL
		if thumbPath, thumbErr := downloader.DownloadThumbnail(ctx, mgr.StoragePath(), download.ID, result.ThumbnailURL); thumbErr == nil {
			download.ThumbnailPath = &thumbPath
		}
	}
	if result.Metadata != nil {
		download.Metadata = db.JSON[map[string]any]{V: result.Metadata}
	}

	if err := model.Save(ctx, &download); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.DownloadCompleted{DownloadID: download.ID})
}

func markDownloadFailed(ctx context.Context, download *models.Download, dlErr error) error {
	now := date.Now(ctx)
	msg := dlErr.Error()
	download.Status = models.StatusFailed
	download.ErrorMessage = &msg
	download.CompletedAt = &now

	if err := model.Save(ctx, download); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.DownloadFailed{
		DownloadID: download.ID,
		Error:      msg,
	})
}
