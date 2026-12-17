package feature_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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

func TestMemberCanDeleteAndBulkDeleteOwnDownloads(t *testing.T) {
	client := tests.New(t)
	memberA := client.Create(factories.User)
	memberB := client.Create(factories.User)

	dlA1 := client.Create(factories.Download, func(d *models.Download) { d.UserID = &memberA.ID })
	dlA2 := client.Create(factories.Download, func(d *models.Download) { d.UserID = &memberA.ID })
	dlA3 := client.Create(factories.Download, func(d *models.Download) { d.UserID = &memberA.ID })
	dlB := client.Create(factories.Download, func(d *models.Download) { d.UserID = &memberB.ID })

	// Member A cannot delete Member B's download.
	client.ActingAs(&memberA).Delete(fmt.Sprintf("/downloads/%d", dlB.ID)).AssertNotFound()

	// Member A can delete own single download.
	client.ActingAs(&memberA).
		From("/").
		Delete(fmt.Sprintf("/downloads/%d", dlA1.ID)).
		AssertRedirect("/")

	// Member A can bulk delete own downloads (Member B's ID is ignored).
	client.ActingAs(&memberA).
		From("/downloads").
		PostJSON("/downloads/bulk-delete", map[string]any{
			"ids": []int64{dlA2.ID, dlA3.ID, dlB.ID},
		}).
		AssertRedirect("/downloads")

	// Verify Member B's download is untouched while Member A's 3 are soft-deleted.
	remaining, err := db.Table("downloads").WhereEq("user_id", memberA.ID).WhereNull("deleted_at").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Errorf("expected 0 active downloads for member A, got %d", remaining)
	}

	remainingB, err := db.Table("downloads").WhereEq("user_id", memberB.ID).WhereNull("deleted_at").Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if remainingB != 1 {
		t.Errorf("expected 1 active download for member B, got %d", remainingB)
	}

	// Disabling allow_member_delete blocks member deletion.
	if err := models.SetSetting(client.Context(), models.SettingAllowMemberDelete, false); err != nil {
		t.Fatal(err)
	}
	dlA4 := client.Create(factories.Download, func(d *models.Download) { d.UserID = &memberA.ID })
	client.ActingAs(&memberA).Delete(fmt.Sprintf("/downloads/%d", dlA4.ID)).AssertForbidden()
	client.ActingAs(&memberA).PostJSON("/downloads/bulk-delete", map[string]any{"ids": []int64{dlA4.ID}}).AssertForbidden()
}

func TestDownloadUsesSanitizedVideoTitleUpToMaxLength(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)

	tmpDir := t.TempDir()
	services.From(client.Context()).Downloader = downloader.NewManager(downloader.Config{StoragePath: tmpDir})
	videoPath := filepath.Join(tmpDir, "clip.mp4")
	if err := os.WriteFile(videoPath, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}

	longTitle := "My / Awesome: Video? " + strings.Repeat("x", 120)
	dl := client.Create(factories.Download, func(d *models.Download) {
		d.UserID = &member.ID
		d.Status = models.StatusCompleted
		d.Title = &longTitle
		d.FilePath = &videoPath
	})

	res := client.ActingAs(&member).Get(fmt.Sprintf("/downloads/%d/file", dl.ID))
	res.AssertOK()

	disp := res.Header.Get("Content-Disposition")
	if !strings.Contains(disp, "My Awesome Video ") || !strings.Contains(disp, ".mp4") {
		t.Errorf("expected sanitized title filename in Content-Disposition, got %q", disp)
	}
}

func TestBatchedDownloadStatusRespectsOwnershipAndAdminAccess(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User.State(factories.Admin))
	memberA := client.Create(factories.User)
	memberB := client.Create(factories.User)

	dlA := client.Create(factories.Download, func(d *models.Download) { d.UserID = &memberA.ID })
	dlB := client.Create(factories.Download, func(d *models.Download) { d.UserID = &memberB.ID })

	query := fmt.Sprintf("/downloads/status?ids=%d,%d", dlA.ID, dlB.ID)

	resMember := client.ActingAs(&memberA).Get(query)
	resMember.AssertOK()
	if !strings.Contains(resMember.Body, fmt.Sprintf(`"id":%d`, dlA.ID)) ||
		strings.Contains(resMember.Body, fmt.Sprintf(`"id":%d`, dlB.ID)) {
		t.Errorf("expected only member A download in batched status, got %s", resMember.Body)
	}

	resAdmin := client.ActingAs(&adminUser).Get(query)
	resAdmin.AssertOK()
	if !strings.Contains(resAdmin.Body, fmt.Sprintf(`"id":%d`, dlA.ID)) ||
		!strings.Contains(resAdmin.Body, fmt.Sprintf(`"id":%d`, dlB.ID)) {
		t.Errorf("expected both downloads for admin batched status, got %s", resAdmin.Body)
	}
}
