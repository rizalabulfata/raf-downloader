package feature_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/jobs"
	"app/models"
	"app/services"
	"app/support/downloader"
	"app/tests"
)

type stubExtractor struct {
	slug   string
	result downloader.Result
	err    error
}

func (s *stubExtractor) Slug() string { return s.slug }

func (s *stubExtractor) Matches(rawURL string) bool {
	return downloader.MatchesXVideo(rawURL)
}

func (s *stubExtractor) Download(_ context.Context, req downloader.Request) (downloader.Result, error) {
	if s.err != nil {
		return downloader.Result{}, s.err
	}

	res := s.result
	if res.FilePath == "" {
		if err := os.MkdirAll(req.OutputDir, 0o755); err != nil {
			return downloader.Result{}, err
		}
		path := filepath.Join(req.OutputDir, "stub.mp4")
		if err := os.WriteFile(path, []byte("mp4-bytes"), 0o644); err != nil {
			return downloader.Result{}, err
		}
		res.FilePath = path
		res.FileSizeBytes = int64(len("mp4-bytes"))
		res.MimeType = "video/mp4"
	}

	return res, nil
}

func TestQueueDownloadValidationAndQuota(t *testing.T) {
	client := tests.New(t)
	client.Seed("platforms")
	ctx := client.Context()

	dl, err := actions.QueueDownload(ctx, actions.QueueDownloadParams{
		SourceURL: "https://x.com/user/status/123456",
	})
	if err != nil {
		t.Fatalf("expected valid queue download, got %v", err)
	}
	if dl.PlatformSlug != models.PlatformXVideo || dl.Status != models.StatusQueued {
		t.Fatalf("unexpected download state: %+v", dl)
	}

	if _, err := actions.QueueDownload(ctx, actions.QueueDownloadParams{
		SourceURL: "http://127.0.0.1/video/1",
	}); !errors.Is(err, downloader.ErrInvalidURL) {
		t.Fatalf("expected ErrInvalidURL, got %v", err)
	}

	if _, err := db.Table("platforms").WhereEq("slug", models.PlatformXVideo).Update(ctx, db.Values{"enabled": false}); err != nil {
		t.Fatal(err)
	}
	if _, err := actions.QueueDownload(ctx, actions.QueueDownloadParams{
		PlatformSlug: models.PlatformXVideo,
		SourceURL:    "https://x.com/user/status/999",
	}); !errors.Is(err, actions.ErrPlatformDisabled) {
		t.Fatalf("expected ErrPlatformDisabled, got %v", err)
	}

	if _, err := db.Table("platforms").WhereEq("slug", models.PlatformXVideo).Update(ctx, db.Values{"enabled": true}); err != nil {
		t.Fatal(err)
	}

	tgUser := client.Create(factories.TelegramUser.State(factories.AllowedTelegramUser), func(u *models.TelegramUser) {
		u.DailyQuota = 1
	})

	first, err := actions.QueueDownload(ctx, actions.QueueDownloadParams{
		TelegramUserID: &tgUser.ID,
		SourceURL:      "https://x.com/user/status/111",
		RequestedVia:   models.SourceTelegram,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := actions.DeleteDownload(ctx, &first); err != nil {
		t.Fatal(err)
	}

	if _, err := actions.QueueDownload(ctx, actions.QueueDownloadParams{
		TelegramUserID: &tgUser.ID,
		SourceURL:      "https://x.com/user/status/222",
		RequestedVia:   models.SourceTelegram,
	}); !errors.Is(err, actions.ErrQuotaExceeded) {
		t.Fatalf("expected ErrQuotaExceeded even after soft delete, got %v", err)
	}
}

func TestProcessDownloadJobSuccessAndFailure(t *testing.T) {
	client := tests.New(t)
	client.Seed("platforms")
	client.Seed("settings")
	dispatched := eventtest.New(client)
	tmpDir := t.TempDir()

	services.From(client.Context()).Downloader = downloader.NewManager(
		downloader.Config{StoragePath: tmpDir},
		&stubExtractor{
			slug: models.PlatformXVideo,
			result: downloader.Result{
				Title:           "Sample clip",
				AuthorHandle:    "biduanssavers",
				DurationSeconds: 45,
			},
		},
	)

	dl := client.Create(factories.Download)
	client.Attempt(jobs.ProcessDownload{DownloadID: dl.ID}).AssertSucceeded()

	updated, err := model.Find[models.Download](client.Context(), dl.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != models.StatusCompleted || updated.FilePath == nil || updated.ExpiresAt == nil {
		t.Fatalf("expected completed download with file_path and expires_at, got %+v", updated)
	}

	dispatched.AssertDispatched(func(e events.DownloadCompleted) bool {
		return e.DownloadID == dl.ID
	})

	services.From(client.Context()).Downloader = downloader.NewManager(
		downloader.Config{StoragePath: tmpDir},
		&stubExtractor{
			slug: models.PlatformXVideo,
			err:  errors.New("extractor failed"),
		},
	)
	failedDL := client.Create(factories.Download)
	client.Attempt(jobs.ProcessDownload{DownloadID: failedDL.ID}).AssertSucceeded()

	failedUpdated, err := model.Find[models.Download](client.Context(), failedDL.ID)
	if err != nil {
		t.Fatal(err)
	}
	if failedUpdated.Status != models.StatusFailed || failedUpdated.ErrorMessage == nil {
		t.Fatalf("expected failed download with error_message, got %+v", failedUpdated)
	}

	dispatched.AssertDispatched(func(e events.DownloadFailed) bool {
		return e.DownloadID == failedDL.ID
	})
}

func TestFailStuckDownloadsJob(t *testing.T) {
	client := tests.New(t)
	dispatched := eventtest.New(client)
	now := date.Now(client.Context())

	staleAt := now.Add(-15 * time.Minute)
	freshAt := now.Add(-2 * time.Minute)

	stale := client.Create(factories.Download, func(d *models.Download) {
		d.Status = models.StatusProcessing
		d.StartedAt = &staleAt
	})
	fresh := client.Create(factories.Download, func(d *models.Download) {
		d.Status = models.StatusProcessing
		d.StartedAt = &freshAt
	})

	client.Attempt(jobs.FailStuckDownloads{}).AssertSucceeded()

	staleAfter, _ := model.Find[models.Download](client.Context(), stale.ID)
	freshAfter, _ := model.Find[models.Download](client.Context(), fresh.ID)

	if staleAfter.Status != models.StatusFailed {
		t.Errorf("expected stale download to be marked failed, got %s", staleAfter.Status)
	}
	if freshAfter.Status != models.StatusProcessing {
		t.Errorf("expected fresh download to stay processing, got %s", freshAfter.Status)
	}

	dispatched.AssertDispatched(func(e events.DownloadFailed) bool {
		return e.DownloadID == stale.ID
	})
}

func TestCleanupExpiredDownloadsJob(t *testing.T) {
	client := tests.New(t)
	now := date.Now(client.Context())
	tmpDir := t.TempDir()

	expiredPath := filepath.Join(tmpDir, "expired.mp4")
	activePath := filepath.Join(tmpDir, "active.mp4")
	if err := os.WriteFile(expiredPath, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(activePath, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}

	past := now.Add(-1 * time.Hour)
	future := now.Add(24 * time.Hour)

	expiredDL := client.Create(factories.Download, func(d *models.Download) {
		d.Status = models.StatusCompleted
		d.FilePath = &expiredPath
		d.ExpiresAt = &past
	})
	activeDL := client.Create(factories.Download, func(d *models.Download) {
		d.Status = models.StatusCompleted
		d.FilePath = &activePath
		d.ExpiresAt = &future
	})

	if err := db.Table("telegram_updates").Insert(client.Context(), db.Values{
		"update_id":  int64(9001),
		"created_at": now.Add(-8 * 24 * time.Hour),
	}); err != nil {
		t.Fatal(err)
	}

	client.Attempt(jobs.CleanupExpiredDownloads{}).AssertSucceeded()

	if _, err := os.Stat(expiredPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("expected expired file to be removed, got err=%v", err)
	}
	if _, err := os.Stat(activePath); err != nil {
		t.Errorf("expected active file to remain, got err=%v", err)
	}

	expiredAfter, _ := model.Find[models.Download](client.Context(), expiredDL.ID)
	activeAfter, _ := model.Find[models.Download](client.Context(), activeDL.ID)
	if expiredAfter.FilePath != nil {
		t.Errorf("expected expired file_path to be cleared, got %v", *expiredAfter.FilePath)
	}
	if activeAfter.FilePath == nil {
		t.Error("expected active file_path to remain")
	}

	client.AssertDatabaseMissing("telegram_updates", db.Values{"update_id": int64(9001)})
}
