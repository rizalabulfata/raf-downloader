package feature_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/queuetest"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/support/downloader"
	"app/tests"
)

func TestGuestCannotPostDownloads(t *testing.T) {
	client := tests.New(t)

	client.PostJSON("/downloads", map[string]any{
		"source_url": "https://x.com/user/status/123456",
	}).AssertUnauthorized()
}

func TestMemberIsolationAcrossDownloadsFilesThumbnailsAndRetries(t *testing.T) {
	client := tests.New(t)
	memberA := client.Create(factories.User)
	memberB := client.Create(factories.User)

	tmpDir := t.TempDir()
	services.From(client.Context()).Downloader = downloader.NewManager(downloader.Config{StoragePath: tmpDir})
	videoPath := filepath.Join(tmpDir, "video.mp4")
	thumbPath := filepath.Join(tmpDir, "thumb.jpg")
	if err := os.WriteFile(videoPath, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(thumbPath, []byte("thumb"), 0o644); err != nil {
		t.Fatal(err)
	}

	dlB := client.Create(factories.Download, func(d *models.Download) {
		d.UserID = &memberB.ID
		d.Status = models.StatusCompleted
		d.FilePath = &videoPath
		d.ThumbnailPath = &thumbPath
	})

	client.ActingAs(&memberA).Get(fmt.Sprintf("/downloads/%d", dlB.ID)).AssertNotFound()
	client.ActingAs(&memberA).Get(fmt.Sprintf("/downloads/%d/file", dlB.ID)).AssertNotFound()
	client.ActingAs(&memberA).Get(fmt.Sprintf("/downloads/%d/thumbnail", dlB.ID)).AssertNotFound()
	client.ActingAs(&memberA).Post(fmt.Sprintf("/downloads/%d/retry", dlB.ID), nil).AssertNotFound()

	client.ActingAs(&memberB).Get(fmt.Sprintf("/downloads/%d", dlB.ID)).AssertOK()
	client.ActingAs(&memberB).Get(fmt.Sprintf("/downloads/%d/file", dlB.ID)).AssertOK()
	client.ActingAs(&memberB).Get(fmt.Sprintf("/downloads/%d/thumbnail", dlB.ID)).AssertOK()
}

func TestMemberQuotaAndDuplicateActiveJobReuse(t *testing.T) {
	client := tests.New(t)
	client.Seed("platforms")
	queued := queuetest.New(client)

	member := client.Create(factories.User, func(u *models.User) {
		u.DailyQuota = 1
	})

	// Submitting the same URL while queued reuses the active job.
	client.ActingAs(&member).
		PostJSON("/downloads", map[string]any{
			"source_url": "Check this out https://x.com/user/status/999999!",
		}).
		AssertCreated()

	client.ActingAs(&member).
		PostJSON("/downloads", map[string]any{
			"source_url": "https://x.com/user/status/999999",
		}).
		AssertCreated()

	client.AssertDatabaseCount("downloads", 1)
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessDownload]) bool {
		return job.Job.DownloadID > 0
	})

	// Soft-deleted download still counts toward quota.
	now := date.Now(client.Context())
	if _, err := db.Table("downloads").WhereEq("user_id", member.ID).Update(client.Context(), db.Values{
		"deleted_at": now,
		"updated_at": now,
	}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&member).
		PostJSON("/downloads", map[string]any{
			"source_url": "https://x.com/user/status/888888",
		}).
		AssertUnprocessable()

	client.AssertDatabaseCount("downloads", 1)
	_ = time.Second
}

func TestAdminCanCreateAndDisableMembers(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User.State(factories.Admin))
	member := client.Create(factories.User)

	client.ActingAs(&member).Get("/admin/users").AssertForbidden()

	client.ActingAs(&adminUser).
		Get("/admin/users").
		AssertOK().
		AssertInertia("Admin/Users/Index")

	client.ActingAs(&adminUser).
		From("/admin/users").
		PostJSON("/admin/users", map[string]any{
			"name":        "Invited Member",
			"email":       "invited@example.com",
			"password":    "password123",
			"daily_quota": 30,
			"is_admin":    false,
		}).
		AssertRedirect("/admin/users")

	client.AssertDatabaseHas("users", db.Values{
		"email":       "invited@example.com",
		"daily_quota": 30,
		"is_active":   true,
	})

	// Admin cannot disable themselves.
	client.ActingAs(&adminUser).
		From("/admin/users").
		PatchJSON(fmt.Sprintf("/admin/users/%d", adminUser.ID), map[string]any{
			"is_active":   false,
			"daily_quota": 20,
			"is_admin":    true,
		}).
		AssertUnprocessable()

	// Admin can disable a member.
	client.ActingAs(&adminUser).
		From("/admin/users").
		PatchJSON(fmt.Sprintf("/admin/users/%d", member.ID), map[string]any{
			"is_active":   false,
			"daily_quota": 10,
			"is_admin":    false,
		}).
		AssertRedirect("/admin/users")

	client.AssertDatabaseHas("users", db.Values{
		"id":          member.ID,
		"is_active":   false,
		"daily_quota": 10,
	})
}
