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
	RetentionHours          int    `json:"retention_hours"`
	MaxFileSizeMB           int    `json:"max_file_size_mb"`
	TelegramFallbackEnabled bool   `json:"telegram_fallback_enabled"`
	FilenameStrategy        string `json:"filename_strategy"`
	FilenameMaxLength       int    `json:"filename_max_length"`
	ConfirmBeforeDelete     *bool  `json:"confirm_before_delete"`
	AllowMemberDelete       *bool  `json:"allow_member_delete"`
	DefaultMemberQuota      *int   `json:"default_member_quota"`
	AutoDownloadOnPaste     *bool  `json:"auto_download_on_paste"`
}

func (f *SettingsValues) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RetentionHours, rule.Between(1, 720)),
		rule.Field(&f.MaxFileSizeMB, rule.Between(1, 2048)),
		rule.Field(&f.FilenameStrategy, rule.When(f.FilenameStrategy != "", rule.In("title", "id"))),
		rule.Field(&f.FilenameMaxLength, rule.When(f.FilenameMaxLength != 0, rule.Between(20, 150))),
		rule.Field(&f.DefaultMemberQuota, rule.When(f.DefaultMemberQuota != nil, rule.Between(0, 500))),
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

	filenameStrategy, err := models.GetStringSetting(r, models.SettingFilenameStrategy, "title")
	if err != nil {
		return web.Fail(err)
	}

	filenameMaxLength, err := models.GetIntSetting(r, models.SettingFilenameMaxLength, 100)
	if err != nil {
		return web.Fail(err)
	}

	confirmBeforeDelete, err := models.GetBoolSetting(r, models.SettingConfirmBeforeDelete, true)
	if err != nil {
		return web.Fail(err)
	}

	allowMemberDelete, err := models.GetBoolSetting(r, models.SettingAllowMemberDelete, true)
	if err != nil {
		return web.Fail(err)
	}

	defaultMemberQuota, err := models.GetIntSetting(r, models.SettingDefaultMemberQuota, 20)
	if err != nil {
		return web.Fail(err)
	}

	autoDownloadOnPaste, err := models.GetBoolSetting(r, models.SettingAutoDownloadOnPaste, true)
	if err != nil {
		return web.Fail(err)
	}

	health := services.From(r).Downloader.CheckBinaries(r)

	return inertia.Render("Admin/Settings/Edit", inertia.Props{
		"settings": map[string]any{
			"retention_hours":           retentionHours,
			"max_file_size_mb":          maxFileSizeMB,
			"telegram_fallback_enabled": telegramFallback,
			"filename_strategy":         filenameStrategy,
			"filename_max_length":       filenameMaxLength,
			"confirm_before_delete":     confirmBeforeDelete,
			"allow_member_delete":       allowMemberDelete,
			"default_member_quota":      defaultMemberQuota,
			"auto_download_on_paste":    autoDownloadOnPaste,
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
	if form.FilenameStrategy != "" {
		if err := models.SetSetting(r, models.SettingFilenameStrategy, form.FilenameStrategy); err != nil {
			return web.Fail(err)
		}
	}
	if form.FilenameMaxLength > 0 {
		if err := models.SetSetting(r, models.SettingFilenameMaxLength, form.FilenameMaxLength); err != nil {
			return web.Fail(err)
		}
	}
	if form.ConfirmBeforeDelete != nil {
		if err := models.SetSetting(r, models.SettingConfirmBeforeDelete, *form.ConfirmBeforeDelete); err != nil {
			return web.Fail(err)
		}
	}
	if form.AllowMemberDelete != nil {
		if err := models.SetSetting(r, models.SettingAllowMemberDelete, *form.AllowMemberDelete); err != nil {
			return web.Fail(err)
		}
	}
	if form.DefaultMemberQuota != nil {
		if err := models.SetSetting(r, models.SettingDefaultMemberQuota, *form.DefaultMemberQuota); err != nil {
			return web.Fail(err)
		}
	}
	if form.AutoDownloadOnPaste != nil {
		if err := models.SetSetting(r, models.SettingAutoDownloadOnPaste, *form.AutoDownloadOnPaste); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "success", "Settings saved.")

	return web.Back()
}
