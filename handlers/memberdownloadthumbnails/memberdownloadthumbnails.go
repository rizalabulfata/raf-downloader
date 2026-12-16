package memberdownloadthumbnails

import (
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/downloader"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	id, err := r.PathInt("download")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	query := model.Query[models.Download]().
		WhereEq("id", id).
		WhereNull("deleted_at")
	if !user.IsAdmin {
		query = query.WhereEq("user_id", user.ID)
	}

	download, err := query.First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	if download.ThumbnailPath == nil || *download.ThumbnailPath == "" {
		return web.Abort(http.StatusNotFound)
	}

	safePath, err := downloader.VerifyStoredFile(services.From(r).Downloader.StoragePath(), *download.ThumbnailPath)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.File(safePath)
}
