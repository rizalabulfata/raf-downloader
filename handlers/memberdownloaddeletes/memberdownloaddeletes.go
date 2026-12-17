package memberdownloaddeletes

import (
	"fmt"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type BulkDeleteDownloads struct {
	IDs []int64 `json:"ids"`
}

func (f *BulkDeleteDownloads) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IDs, rule.Required, rule.Min(1), rule.Max(100)),
	)
}

func Store(r *web.Request) *web.Response {
	allowDelete, err := models.GetBoolSetting(r, models.SettingAllowMemberDelete, true)
	if err != nil {
		return web.Fail(err)
	}
	if !allowDelete {
		return web.Abort(http.StatusForbidden)
	}

	form, err := r.Validate[BulkDeleteDownloads]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	downloads, err := model.Query[models.Download]().
		WhereEq("user_id", user.ID).
		WhereNull("deleted_at").
		WhereIn("id", form.IDs).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	deleted := 0
	for i := range downloads {
		if err := actions.DeleteDownload(r, &downloads[i]); err != nil {
			return web.Fail(err)
		}
		deleted++
	}

	if deleted == 1 {
		inertia.Flash(r, "success", "Deleted 1 video.")
	} else {
		inertia.Flash(r, "success", fmt.Sprintf("Deleted %d videos.", deleted))
	}

	return web.Back()
}
