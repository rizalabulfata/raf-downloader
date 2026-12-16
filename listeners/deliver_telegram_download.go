package listeners

import (
	"context"

	"go.laravel.com/queue"

	"app/events"
	"app/jobs"
)

func HandleDownloadCompleted(ctx context.Context, e events.DownloadCompleted) error {
	_, err := queue.Dispatch(ctx, jobs.DeliverTelegramDownload{DownloadID: e.DownloadID})
	return err
}

func HandleDownloadFailed(ctx context.Context, e events.DownloadFailed) error {
	_, err := queue.Dispatch(ctx, jobs.DeliverTelegramDownload{DownloadID: e.DownloadID})
	return err
}
