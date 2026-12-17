package memberdownloads

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/downloader"
)

var firstURLRe = regexp.MustCompile(`https?://[^\s<>"']+`)

type StoreMemberDownload struct {
	SourceURL string `json:"source_url"`
}

func (f *StoreMemberDownload) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SourceURL, rule.Required, rule.Max(2048)),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	downloads, err := model.Query[models.Download]().
		WhereEq("user_id", user.ID).
		WhereNull("deleted_at").
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(16))
	if err != nil {
		return web.Fail(err)
	}
	downloads.WithQueryString()

	return inertia.Render("Downloads/Index", inertia.Props{
		"downloads":  downloads,
		"uiSettings": models.GetMemberUISettings(r),
	})
}

func Store(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	form, err := r.Validate[StoreMemberDownload]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(20)
	key := fmt.Sprintf("member-download:%d", user.ID)
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("source_url", "Too many download requests. Please wait a minute."))
		}
		return web.Fail(err)
	}
	_ = rate.Hit(r, key, limit)

	extracted := extractFirstURL(form.SourceURL)
	if extracted == "" {
		return web.Invalid("source_url", "Paste a valid HTTPS link.")
	}

	dl, err := actions.QueueDownload(r, actions.QueueDownloadParams{
		UserID:       &user.ID,
		SourceURL:    extracted,
		RequestedVia: models.SourceWeb,
	})
	if err != nil {
		switch {
		case errors.Is(err, downloader.ErrInvalidURL):
			return web.Invalid("source_url", "This URL is not valid or not from a supported platform.")
		case errors.Is(err, downloader.ErrUnsupportedPlatform):
			return web.Invalid("source_url", "No enabled platform supports this link.")
		case errors.Is(err, actions.ErrPlatformDisabled):
			return web.Invalid("source_url", "This platform is currently disabled.")
		case errors.Is(err, actions.ErrQuotaExceeded):
			return web.Invalid("source_url", "Daily download limit reached.")
		default:
			return web.Fail(err)
		}
	}

	if dl.Status == models.StatusQueued {
		if err := actions.DispatchDownload(r, dl.ID); err != nil {
			return web.Fail(err)
		}
	}

	if r.WantsJSON() {
		return web.Created(dl)
	}

	return web.Back()
}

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

	return web.JSON(download)
}

func Destroy(r *web.Request) *web.Response {
	allowDelete, err := models.GetBoolSetting(r, models.SettingAllowMemberDelete, true)
	if err != nil {
		return web.Fail(err)
	}
	if !allowDelete {
		return web.Abort(http.StatusForbidden)
	}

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

	if err := actions.DeleteDownload(r, &download); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Video deleted.")

	return web.Back()
}

func extractFirstURL(raw string) string {
	match := firstURLRe.FindString(strings.TrimSpace(raw))
	return strings.TrimRight(match, ".,!?;:)\"'")
}
