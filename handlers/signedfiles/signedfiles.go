package signedfiles

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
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
	if _, err := os.Stat(*download.FilePath); err != nil {
		return web.Abort(http.StatusNotFound)
	}

	ext := filepath.Ext(*download.FilePath)
	if ext == "" {
		ext = ".mp4"
	}

	return web.Download(*download.FilePath, fmt.Sprintf("download-%d%s", download.ID, ext))
}
