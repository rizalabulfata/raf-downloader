package admin

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

type RequireAdmin struct{}

func (RequireAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, models.CanAccessAdmin()); err != nil {
		return web.Fail(err)
	}

	return next(r)
}

type RequireActive struct{}

func (RequireActive) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsActive {
		_ = auth.Logout(r)
		return web.RedirectRoute("login")
	}

	return next(r)
}
