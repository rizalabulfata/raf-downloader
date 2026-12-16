package settings

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type SettingsValues struct {
	RetentionHours          int  `json:"retention_hours"`
	MaxFileSizeMB           int  `json:"max_file_size_mb"`
	TelegramFallbackEnabled bool `json:"telegram_fallback_enabled"`
}

func (f *SettingsValues) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RetentionHours, rule.Between(1, 720)),
		rule.Field(&f.MaxFileSizeMB, rule.Between(1, 2048)),
	)
}

func Edit(r *web.Request) *web.Response {
	retentionHours, err := models.GetIntSetting(r, models.SettingRetentionHours, 24)
	if err != nil {
		return web.Fail(err)
	}

	maxFileSizeMB, err := models.GetIntSetting(r, models.SettingMaxFileSizeMB, 250)
	if err != nil {
		return web.Fail(err)
	}

	telegramFallback, err := models.GetBoolSetting(r, models.SettingTelegramFallbackEnabled, true)
	if err != nil {
		return web.Fail(err)
	}

	health := services.From(r).Downloader.CheckBinaries(r)

	return inertia.Render("Admin/Settings/Edit", inertia.Props{
		"settings": SettingsValues{
			RetentionHours:          retentionHours,
			MaxFileSizeMB:           maxFileSizeMB,
			TelegramFallbackEnabled: telegramFallback,
		},
		"health": health,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsValues]()
	if err != nil {
		return web.Fail(err)
	}

	if err := models.SetSetting(r, models.SettingRetentionHours, form.RetentionHours); err != nil {
		return web.Fail(err)
	}
	if err := models.SetSetting(r, models.SettingMaxFileSizeMB, form.MaxFileSizeMB); err != nil {
		return web.Fail(err)
	}
	if err := models.SetSetting(r, models.SettingTelegramFallbackEnabled, form.TelegramFallbackEnabled); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Settings saved.")

	return web.Back()
}
