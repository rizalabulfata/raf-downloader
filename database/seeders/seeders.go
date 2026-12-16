package seeders

import (
	"context"
	"database/sql"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
	{Name: "platforms", Run: platforms, WithoutEvents: true},
	{Name: "settings", Run: settings, WithoutEvents: true},
}

func database(ctx context.Context) error {
	if err := platforms(ctx); err != nil {
		return err
	}

	if err := settings(ctx); err != nil {
		return err
	}

	_, err := model.Query[models.User]().WhereEq("email", "test@example.com").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = factories.User.Create(ctx, func(user *models.User) {
			user.Name = "Test User"
			user.Email = "test@example.com"
		})
	}

	return err
}

func platforms(ctx context.Context) error {
	now := date.Now(ctx)

	rows := []db.Values{
		{
			"slug":                  models.PlatformTikTokVideo,
			"name":                  "TikTok Video",
			"enabled":               true,
			"extractor_driver":      "ytdlp",
			"max_quality":           "best",
			"rate_limit_per_minute": 30,
			"config":                "{}",
			"created_at":            now,
			"updated_at":            now,
		},
		{
			"slug":                  models.PlatformXVideo,
			"name":                  "X / Twitter Video",
			"enabled":               true,
			"extractor_driver":      "ytdlp",
			"max_quality":           "best",
			"rate_limit_per_minute": 30,
			"config":                "{}",
			"created_at":            now,
			"updated_at":            now,
		},
		{
			"slug":                  models.PlatformTikTokStory,
			"name":                  "TikTok Story",
			"enabled":               false,
			"extractor_driver":      "ytdlp",
			"max_quality":           "best",
			"rate_limit_per_minute": 20,
			"config":                "{}",
			"created_at":            now,
			"updated_at":            now,
		},
		{
			"slug":                  models.PlatformInstagramReel,
			"name":                  "Instagram",
			"enabled":               false,
			"extractor_driver":      "ytdlp",
			"max_quality":           "best",
			"rate_limit_per_minute": 20,
			"config":                "{}",
			"created_at":            now,
			"updated_at":            now,
		},
		{
			"slug":                  models.PlatformYouTubeVideo,
			"name":                  "YouTube",
			"enabled":               false,
			"extractor_driver":      "ytdlp",
			"max_quality":           "best",
			"rate_limit_per_minute": 20,
			"config":                "{}",
			"created_at":            now,
			"updated_at":            now,
		},
	}

	_, err := db.Table("platforms").Upsert(
		ctx,
		rows,
		[]string{"slug"},
		[]string{"name", "extractor_driver", "updated_at"},
	)

	return err
}

func settings(ctx context.Context) error {
	defaults := map[string]any{
		models.SettingRetentionHours:          24,
		models.SettingMaxFileSizeMB:           250,
		models.SettingTelegramFallbackEnabled: true,
	}

	for key, val := range defaults {
		exists, err := db.Table("app_settings").WhereEq("key", key).Exists(ctx)
		if err != nil {
			return err
		}
		if !exists {
			if err := models.SetSetting(ctx, key, val); err != nil {
				return err
			}
		}
	}

	return nil
}
