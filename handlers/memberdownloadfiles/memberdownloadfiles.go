package memberdownloadfiles

import (
	"database/sql"
	"errors"
	"net/http"
	"path/filepath"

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

	if download.FilePath == nil || *download.FilePath == "" {
		return web.Abort(http.StatusNotFound)
	}

	safePath, err := downloader.VerifyStoredFile(services.From(r).Downloader.StoragePath(), *download.FilePath)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	strategy, _ := models.GetStringSetting(r, models.SettingFilenameStrategy, "title")
	maxLen, _ := models.GetIntSetting(r, models.SettingFilenameMaxLength, 100)
	filename := downloader.BuildDownloadFilename(download.ID, download.Title, filepath.Ext(safePath), strategy, maxLen)

	return web.Download(safePath, filename)
}
