package memberdownloadretries

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	id, err := r.PathInt("download")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	download, err := model.Query[models.Download]().
		WhereEq("id", id).
		WhereEq("user_id", user.ID).
		WhereNull("deleted_at").
		First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	if download.Status == models.StatusFailed {
		if err := actions.RetryDownload(r, &download); err != nil {
			return web.Fail(err)
		}
		return web.Back()
	}

	if download.Status == models.StatusCompleted && download.FilePath == nil {
		fresh, err := actions.QueueDownload(r, actions.QueueDownloadParams{
			UserID:       &user.ID,
			PlatformSlug: download.PlatformSlug,
			SourceURL:    download.SourceURL,
			RequestedVia: models.SourceWeb,
			Quality:      download.Quality,
		})
		if err != nil {
			if errors.Is(err, actions.ErrQuotaExceeded) {
				return web.Invalid("source_url", "Daily download limit reached.")
			}
			return web.Fail(err)
		}

		if err := actions.DispatchDownload(r, fresh.ID); err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}
