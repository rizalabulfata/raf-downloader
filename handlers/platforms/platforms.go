package platforms

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type PlatformRow struct {
	models.Platform
	HasExtractor bool `json:"has_extractor"`
}

type UpdatePlatform struct {
	Enabled            bool   `json:"enabled"`
	MaxQuality         string `json:"max_quality"`
	RateLimitPerMinute int    `json:"rate_limit_per_minute"`
}

func (f *UpdatePlatform) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MaxQuality, rule.Required, rule.In("best", "1080p", "720p", "540p")),
		rule.Field(&f.RateLimitPerMinute, rule.Between(1, 1000)),
	)
}

func Index(r *web.Request) *web.Response {
	list, err := model.Query[models.Platform]().OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	mgr := services.From(r).Downloader
	rows := make([]PlatformRow, len(list))
	for i, p := range list {
		rows[i] = PlatformRow{
			Platform:     p,
			HasExtractor: mgr.HasExtractor(p.Slug),
		}
	}

	return inertia.Render("Admin/Platforms/Index", inertia.Props{
		"platforms": rows,
	})
}

func Update(r *web.Request) *web.Response {
	platform, err := model.FromRoute[models.Platform](r, "platform")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[UpdatePlatform]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Enabled && !services.From(r).Downloader.HasExtractor(platform.Slug) {
		return web.Invalid("enabled", "This platform does not have an extractor yet.")
	}

	platform.Enabled = form.Enabled
	platform.MaxQuality = form.MaxQuality
	platform.RateLimitPerMinute = form.RateLimitPerMinute

	if err := model.Save(r, &platform); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Platform updated.")

	return web.Back()
}
