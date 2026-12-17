package feature_test

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/support/downloader"
	"app/tests"
)

func TestDashboardRendersMetricsAndRecentDownloads(t *testing.T) {
	client := tests.New(t)
	client.Seed("platforms")
	adminUser := client.Create(factories.User.State(factories.Admin))
	client.Create(factories.Download)

	client.ActingAs(&adminUser).
		Get("/admin").
		AssertOK().
		AssertInertia("Admin/Dashboard").
		AssertProp("metrics.downloads_24h", 1).
		AssertProp("metrics.active_queue", 1)
}

func TestAdminCanQueueFilterRetryDownloadAndDelete(t *testing.T) {
	client := tests.New(t)
	client.Seed("platforms")
	adminUser := client.Create(factories.User.State(factories.Admin))
	queued := queuetest.New(client)

	client.ActingAs(&adminUser).
		From("/admin").
		Post("/admin/downloads", url.Values{
			"source_url": {"https://x.com/biduanssavers/status/2133030639243039067/video/1"},
		}).
		AssertRedirect("/admin")

	client.AssertDatabaseHas("downloads", db.Values{
		"platform_slug": models.PlatformXVideo,
		"status":        models.StatusQueued,
		"requested_via": models.SourceWeb,
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessDownload]) bool {
		return job.Job.DownloadID > 0
	})

	client.ActingAs(&adminUser).
		From("/admin").
		Post("/admin/downloads", url.Values{
			"source_url": {"http://127.0.0.1/bad"},
		}).
		AssertRedirectBackWithErrors("source_url")

	failedDL := client.Create(factories.Download, func(d *models.Download) {
		d.Status = models.StatusFailed
	})

	client.ActingAs(&adminUser).
		Get("/admin/downloads?status=failed").
		AssertOK().
		AssertInertia("Admin/Downloads/Index")

	client.ActingAs(&adminUser).
		Get(fmt.Sprintf("/admin/downloads/%d", failedDL.ID)).
		AssertOK().
		AssertInertia("Admin/Downloads/Show")

	client.ActingAs(&adminUser).
		From(fmt.Sprintf("/admin/downloads/%d", failedDL.ID)).
		Post(fmt.Sprintf("/admin/downloads/%d/retry", failedDL.ID), nil).
		AssertRedirect(fmt.Sprintf("/admin/downloads/%d", failedDL.ID))

	reloaded, err := model.Find[models.Download](client.Context(), failedDL.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Status != models.StatusQueued {
		t.Errorf("expected retried download to be queued, got %s", reloaded.Status)
	}

	tmpDir := t.TempDir()
	services.From(client.Context()).Downloader = downloader.NewManager(downloader.Config{StoragePath: tmpDir})
	filePath := filepath.Join(tmpDir, "clip.mp4")
	if err := os.WriteFile(filePath, []byte("video-data"), 0o644); err != nil {
		t.Fatal(err)
	}
	completedDL := client.Create(factories.Download, func(d *models.Download) {
		d.Status = models.StatusCompleted
		d.FilePath = &filePath
	})

	client.ActingAs(&adminUser).
		Get(fmt.Sprintf("/admin/downloads/%d/file", completedDL.ID)).
		AssertOK()

	client.ActingAs(&adminUser).
		Delete(fmt.Sprintf("/admin/downloads/%d", completedDL.ID)).
		AssertRedirect("/admin/downloads")

	deletedAfter, err := model.Find[models.Download](client.Context(), completedDL.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deletedAfter.DeletedAt == nil {
		t.Error("expected download to be soft-deleted")
	}
}

func TestAdminCanUpdatePlatformsAndIsBlockedWithoutExtractor(t *testing.T) {
	client := tests.New(t)
	client.Seed("platforms")
	adminUser := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&adminUser).
		Get("/admin/platforms").
		AssertOK().
		AssertInertia("Admin/Platforms/Index")

	xPlatform, err := model.Query[models.Platform]().WhereEq("slug", models.PlatformXVideo).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).
		From("/admin/platforms").
		PatchJSON(fmt.Sprintf("/admin/platforms/%d", xPlatform.ID), map[string]any{
			"enabled":               true,
			"max_quality":           "720p",
			"rate_limit_per_minute": 45,
		}).
		AssertRedirect("/admin/platforms")

	client.AssertDatabaseHas("platforms", db.Values{
		"id":                    xPlatform.ID,
		"max_quality":           "720p",
		"rate_limit_per_minute": 45,
	})

	storyPlatform, err := model.Query[models.Platform]().WhereEq("slug", models.PlatformTikTokStory).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).
		From("/admin/platforms").
		PatchJSON(fmt.Sprintf("/admin/platforms/%d", storyPlatform.ID), map[string]any{
			"enabled":               true,
			"max_quality":           "best",
			"rate_limit_per_minute": 20,
		}).
		AssertRedirect("/admin/platforms")

	client.AssertDatabaseHas("platforms", db.Values{
		"id":      storyPlatform.ID,
		"enabled": true,
	})

	unsupported := models.Platform{
		Slug:               "vimeo_video",
		Name:               "Vimeo",
		ExtractorDriver:    "ytdlp",
		MaxQuality:         "best",
		RateLimitPerMinute: 20,
	}
	if err := model.Create(client.Context(), &unsupported); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&adminUser).
		From("/admin/platforms").
		PatchJSON(fmt.Sprintf("/admin/platforms/%d", unsupported.ID), map[string]any{
			"enabled":               true,
			"max_quality":           "best",
			"rate_limit_per_minute": 20,
		}).
		AssertUnprocessable()
}

func TestAdminCanViewAndUpdateSettings(t *testing.T) {
	client := tests.New(t)
	client.Seed("settings")
	adminUser := client.Create(factories.User.State(factories.Admin))

	client.ActingAs(&adminUser).
		Get("/admin/settings").
		AssertOK().
		AssertInertia("Admin/Settings/Edit").
		AssertProp("settings.retention_hours", 24).
		AssertProp("settings.max_file_size_mb", 250)

	client.ActingAs(&adminUser).
		From("/admin/settings").
		Patch("/admin/settings", url.Values{
			"retention_hours":           {"48"},
			"max_file_size_mb":          {"500"},
			"telegram_fallback_enabled": {"0"},
		}).
		AssertRedirect("/admin/settings")

	retention, err := models.GetIntSetting(client.Context(), models.SettingRetentionHours, 0)
	if err != nil {
		t.Fatal(err)
	}
	if retention != 48 {
		t.Errorf("expected retention_hours 48, got %d", retention)
	}

	fallback, err := models.GetBoolSetting(client.Context(), models.SettingTelegramFallbackEnabled, true)
	if err != nil {
		t.Fatal(err)
	}
	if fallback {
		t.Error("expected telegram_fallback_enabled to be false")
	}
}

func TestAdminCanViewReportsAndExportCSV(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User.State(factories.Admin))
	member := client.Create(factories.User, func(u *models.User) {
		u.Name = "Report Member"
	})

	client.ActingAs(&member).Get("/admin/reports").AssertForbidden()

	size := int64(1024 * 1024)
	client.Create(factories.Download, func(d *models.Download) {
		d.UserID = &member.ID
		d.PlatformSlug = models.PlatformXVideo
		d.Status = models.StatusCompleted
		d.FileSizeBytes = &size
	})

	client.ActingAs(&adminUser).
		Get("/admin/reports?range=30d").
		AssertOK().
		AssertInertia("Admin/Reports/Index").
		AssertProp("summary.total", 1).
		AssertProp("summary.completed", 1).
		AssertProp("summary.unique_users", 1)

	csvRes := client.ActingAs(&adminUser).Get("/admin/reports/export?range=30d")
	csvRes.AssertOK()
	if !strings.Contains(csvRes.Header.Get("Content-Type"), "text/csv") {
		t.Errorf("expected text/csv Content-Type, got %q", csvRes.Header.Get("Content-Type"))
	}
	if !strings.Contains(csvRes.Body, "Report Member") || !strings.Contains(csvRes.Body, models.PlatformXVideo) {
		t.Errorf("expected requester and platform in CSV export, got %s", csvRes.Body)
	}
}
