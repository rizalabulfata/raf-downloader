package signedfiles

import (
	"net/http"
	"path/filepath"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/downloader"
)

func Show(r *web.Request) *web.Response {
	download, err := model.FromRoute[models.Download](r, "download")
	if err != nil {
		return web.Fail(err)
	}

	if download.DeletedAt != nil || download.FilePath == nil || *download.FilePath == "" {
		return web.Abort(http.StatusNotFound)
	}
	if download.IsExpired(date.Now(r)) {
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
