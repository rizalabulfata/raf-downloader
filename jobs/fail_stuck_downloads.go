package jobs

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type FailStuckDownloads struct{}

func (FailStuckDownloads) JobName() string {
	return "downloads.fail_stuck"
}

func (FailStuckDownloads) Handle(ctx context.Context) error {
	now := date.Now(ctx)
	cutoff := now.Add(-10 * time.Minute)

	stuck, err := model.Query[models.Download]().
		WhereEq("status", models.StatusProcessing).
		WhereNull("deleted_at").
		Where("started_at", "<", cutoff).
		Get(ctx)
	if err != nil {
		return err
	}

	const msg = "download timed out while processing"

	for _, item := range stuck {
		updated, err := db.Table("downloads").
			WhereEq("id", item.ID).
			WhereEq("status", models.StatusProcessing).
			Update(ctx, db.Values{
				"status":        models.StatusFailed,
				"error_message": msg,
				"completed_at":  now,
				"updated_at":    now,
			})
		if err != nil {
			return err
		}
		if updated == 0 {
			continue
		}

		if err := event.Dispatch(ctx, events.DownloadFailed{
			DownloadID: item.ID,
			Error:      msg,
		}); err != nil {
			return err
		}
	}

	return nil
}
