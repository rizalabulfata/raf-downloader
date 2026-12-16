package telegramcommands

import (
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
	"app/support/telegram"
)

type UpdateCommands struct {
	DownloadXVideo      string `json:"download_x_video"`
	DownloadTikTokVideo string `json:"download_tiktok_video"`
	DownloadTikTokStory string `json:"download_tiktok_story"`
	DownloadInstagram   string `json:"download_instagram"`
	DownloadYouTube     string `json:"download_youtube"`
	Download            string `json:"download"`
	Status              string `json:"status"`
	History             string `json:"history"`
}

func Update(r *web.Request) *web.Response {
	form, err := r.Bind[UpdateCommands]()
	if err != nil {
		return web.Fail(err)
	}

	fields := []struct {
		key string
		val string
	}{
		{telegram.CmdDownloadXVideo, form.DownloadXVideo},
		{telegram.CmdDownloadTikTokVideo, form.DownloadTikTokVideo},
		{telegram.CmdDownloadTikTokStory, form.DownloadTikTokStory},
		{telegram.CmdDownloadInstagram, form.DownloadInstagram},
		{telegram.CmdDownloadYouTube, form.DownloadYouTube},
		{telegram.CmdDownload, form.Download},
		{telegram.CmdStatus, form.Status},
		{telegram.CmdHistory, form.History},
	}

	cmdMap := make(map[string]string, len(fields))
	seen := make(map[string]string, len(fields))

	for _, f := range fields {
		cleaned := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(f.val, "/")))
		if !telegram.ValidateCommandName(cleaned) {
			return web.Invalid(f.key, "Use 1 to 32 lowercase letters, digits, or underscores (start and help are reserved).")
		}
		if prevKey, exists := seen[cleaned]; exists && prevKey != f.key {
			return web.Invalid(f.key, "Each command must have a unique name.")
		}
		seen[cleaned] = f.key
		cmdMap[f.key] = cleaned
	}

	if err := models.SetSetting(r, models.SettingTelegramCommands, cmdMap); err != nil {
		return web.Fail(err)
	}

	svc := services.From(r)
	if svc.Telegram.Configured() {
		if err := svc.Telegram.SetMyCommands(r, telegram.BuildBotCommands(cmdMap)); err != nil {
			inertia.Flash(r, "error", "Commands saved locally, but failed to sync with Telegram: "+err.Error())
			return web.Back()
		}
		inertia.Flash(r, "success", "Telegram commands saved and synced.")
		return web.Back()
	}

	inertia.Flash(r, "success", "Telegram commands saved.")

	return web.Back()
}
