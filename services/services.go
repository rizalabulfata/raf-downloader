package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/support/downloader"
	"app/support/telegram"
)

type AppConfig struct {
	YTDLPPath             string
	FFMPEGPath            string
	YTDLPProxyURL         string
	YTDLPCookiesPath      string
	DownloadStoragePath   string
	TelegramBotToken      string
	TelegramWebhookSecret string
	TelegramWebhookURL    string
}

type Services struct {
	Config     AppConfig
	Downloader *downloader.Manager
	Telegram   telegram.Client
}

func New(env *config.Env, app *laravel.App) Services {
	appCfg := AppConfig{
		YTDLPPath:             env.String("YTDLP_PATH", "yt-dlp"),
		FFMPEGPath:            env.String("FFMPEG_PATH", "ffmpeg"),
		YTDLPProxyURL:         env.String("YTDLP_PROXY_URL", ""),
		YTDLPCookiesPath:      env.String("YTDLP_COOKIES_PATH", ""),
		DownloadStoragePath:   env.String("DOWNLOAD_STORAGE_PATH", "storage/app/downloads"),
		TelegramBotToken:      env.String("TELEGRAM_BOT_TOKEN", ""),
		TelegramWebhookSecret: env.String("TELEGRAM_WEBHOOK_SECRET", ""),
		TelegramWebhookURL:    env.String("TELEGRAM_WEBHOOK_URL", ""),
	}

	dlCfg := downloader.Config{
		YTDLPPath:   appCfg.YTDLPPath,
		FFMPEGPath:  appCfg.FFMPEGPath,
		ProxyURL:    appCfg.YTDLPProxyURL,
		CookiesPath: appCfg.YTDLPCookiesPath,
		StoragePath: appCfg.DownloadStoragePath,
	}

	manager := downloader.NewManager(
		dlCfg,
		downloader.NewTikTokVideoExtractor(dlCfg),
		downloader.NewTikTokStoryExtractor(dlCfg),
		downloader.NewXVideoExtractor(dlCfg),
		downloader.NewInstagramExtractor(dlCfg),
		downloader.NewYouTubeExtractor(dlCfg),
	)

	return Services{
		Config:     appCfg,
		Downloader: manager,
		Telegram:   telegram.NewHTTPClient(appCfg.TelegramBotToken),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
