package welcome

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return inertia.Render("Welcome", inertia.Props{
			"guest": true,
		})
	}
	if !user.IsActive {
		_ = auth.Logout(r)
		return inertia.Render("Welcome", inertia.Props{
			"guest": true,
		})
	}

	platforms, err := model.Query[models.Platform]().
		WhereEq("enabled", true).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recentDownloads, err := model.Query[models.Download]().
		WhereEq("user_id", user.ID).
		WhereNull("deleted_at").
		Latest("created_at").
		OrderByDesc("id").
		Limit(12).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	quota, err := actions.UserQuotaStatus(r, user.ID, user.DailyQuota)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Welcome", inertia.Props{
		"guest":           false,
		"platforms":       platforms,
		"recentDownloads": recentDownloads,
		"quota":           quota,
		"uiSettings":      models.GetMemberUISettings(r),
	})
}
