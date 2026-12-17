package downloads

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/downloader"
)

type Filters struct {
	Status   string `query:"status" json:"status"`
	Platform string `query:"platform" json:"platform"`
	Search   string `query:"search" json:"search"`
}

type NewDownload struct {
	SourceURL    string `json:"source_url"`
	PlatformSlug string `json:"platform_slug"`
}

func (f *NewDownload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SourceURL, rule.Required, rule.Max(2048)),
	)
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Download]().WhereNull("deleted_at")

	switch filters.Status {
	case models.StatusQueued, models.StatusProcessing, models.StatusCompleted, models.StatusFailed:
		query = query.WhereEq("status", filters.Status)
	}
	if filters.Platform != "" {
		query = query.WhereEq("platform_slug", filters.Platform)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		pattern := "%" + search + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Download]) *model.Builder[models.Download] {
			return q.WhereLike("source_url", pattern, false).OrWhereLike("title", pattern, false)
		})
	}

	downloads, err := query.With("user", "telegram_user").
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}
	downloads.WithQueryString()

	platforms, err := model.Query[models.Platform]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Downloads/Index", inertia.Props{
		"downloads": downloads,
		"platforms": platforms,
		"filters":   filters,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewDownload]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	download, err := actions.QueueDownload(r, actions.QueueDownloadParams{
		UserID:       &user.ID,
		PlatformSlug: strings.TrimSpace(form.PlatformSlug),
		SourceURL:    form.SourceURL,
		RequestedVia: models.SourceWeb,
	})
	if err != nil {
		switch {
		case errors.Is(err, downloader.ErrInvalidURL):
			return web.Invalid("source_url", "Enter a valid HTTPS TikTok or X/Twitter video URL.")
		case errors.Is(err, downloader.ErrUnsupportedPlatform):
			return web.Invalid("source_url", "No supported extractor matches this URL.")
		case errors.Is(err, actions.ErrPlatformDisabled):
			return web.Invalid("source_url", "This platform is currently disabled.")
		default:
			return web.Fail(err)
		}
	}

	if err := actions.DispatchDownload(r, download.ID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Download queued.")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("download")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	download, err := model.Query[models.Download]().
		With("user", "telegram_user").
		WhereEq("id", id).
		WhereNull("deleted_at").
		First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Downloads/Show", inertia.Props{
		"download": download,
	})
}

func Destroy(r *web.Request) *web.Response {
	download, err := model.FromRoute[models.Download](r, "download")
	if err != nil {
		return web.Fail(err)
	}
	if download.DeletedAt != nil {
		return web.Abort(http.StatusNotFound)
	}

	if err := actions.DeleteDownload(r, &download); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Download deleted.")

	return web.RedirectRoute("admin.downloads.index")
}
