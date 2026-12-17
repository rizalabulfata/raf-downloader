package admin

import (
	"net/url"
	"strings"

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

type ForceHTTPSRedirects struct {
	AppURL string
}

func (f ForceHTTPSRedirects) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil || !strings.HasPrefix(strings.ToLower(strings.TrimSpace(f.AppURL)), "https://") {
		return res
	}

	parsed, err := url.Parse(strings.TrimSpace(f.AppURL))
	if err != nil || parsed.Host == "" {
		return res
	}

	rewrite := func(target *web.Response) {
		loc := target.Header.Get("Location")
		if loc == "" {
			return
		}
		if strings.HasPrefix(loc, "http://"+parsed.Host) || strings.HasPrefix(loc, "http://www."+parsed.Host) {
			target.Header.Set("Location", "https://"+strings.TrimPrefix(loc, "http://"))
		}
	}

	rewrite(res)
	return res.Then(func(_ *web.Request, target *web.Response) error {
		rewrite(target)
		return nil
	})
}
