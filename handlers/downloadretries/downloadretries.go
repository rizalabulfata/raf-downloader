package downloadretries

import (
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	download, err := model.FromRoute[models.Download](r, "download")
	if err != nil {
		return web.Fail(err)
	}
	if download.DeletedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.RetryDownload(r, &download); err != nil {
		if errors.Is(err, actions.ErrNotRetryable) {
			inertia.Flash(r, "error", "Only failed downloads can be retried.")
			return web.Back()
		}

		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Download re-queued.")

	return web.Back()
}
