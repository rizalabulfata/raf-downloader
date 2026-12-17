package feature_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"
	"go.laravel.com/urls"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/support/downloader"
	"app/tests"
)

func TestFileRoutesBlockPathTraversalOutsideStorageDir(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_KEY": "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"APP_URL": "https://example.test",
	}))
	adminUser := client.Create(factories.User.State(factories.Admin))

	storageDir := t.TempDir()
	outsideDir := t.TempDir()
	services.From(client.Context()).Downloader = downloader.NewManager(downloader.Config{StoragePath: storageDir})

	outsideFile := filepath.Join(outsideDir, "secret.txt")
	if err := os.WriteFile(outsideFile, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}

	future := date.Now(client.Context()).Add(time.Hour)
	dl := client.Create(factories.Download, func(d *models.Download) {
		d.Status = models.StatusCompleted
		d.FilePath = &outsideFile
		d.ExpiresAt = &future
	})

	client.ActingAs(&adminUser).
		Get(fmt.Sprintf("/admin/downloads/%d/file", dl.ID)).
		AssertNotFound()

	signedURL, err := urls.TemporarySignedRouteUntil(client.Context(), "files.show", future, "download", dl.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(signedURL).AssertNotFound()
}

func TestRetryingCompletedTelegramDownloadWithDeliveryErrorOnlyDispatchesDelivery(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User.State(factories.Admin))
	queued := queuetest.New(client)

	deliveryErr := "telegram upload timed out"
	dl := client.Create(factories.Download, func(d *models.Download) {
		d.RequestedVia = models.SourceTelegram
		d.Status = models.StatusCompleted
		d.DeliveryError = &deliveryErr
	})

	client.ActingAs(&adminUser).
		From(fmt.Sprintf("/admin/downloads/%d", dl.ID)).
		Post(fmt.Sprintf("/admin/downloads/%d/retry", dl.ID), nil).
		AssertRedirect(fmt.Sprintf("/admin/downloads/%d", dl.ID))

	queued.AssertPushed(func(job queuetest.Job[jobs.DeliverTelegramDownload]) bool {
		return job.Job.DownloadID == dl.ID
	})
	queued.AssertNotPushed(func(job queuetest.Job[jobs.ProcessDownload]) bool {
		return job.Job.DownloadID == dl.ID
	})
}

func TestAdminRoutesEnforceAuthAndAdminRole(t *testing.T) {
	client := tests.New(t)
	member := client.Create(factories.User)

	routes := []string{
		"/admin",
		"/admin/downloads",
		"/admin/platforms",
		"/admin/telegram",
		"/admin/settings",
	}

	for _, path := range routes {
		client.Get(path).AssertRedirect("/login")
	}

	for _, path := range routes {
		client.ActingAs(&member).Get(path).AssertForbidden()
	}
}

func TestForceHTTPSRedirectsOnAdminDeleteWhenAppURLIsHTTPS(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://download.mila-rizal.space",
	}))
	adminUser := client.Create(factories.User.State(factories.Admin))
	dl := client.Create(factories.Download)

	client.WithoutRedirects().
		ActingAs(&adminUser).
		Delete(fmt.Sprintf("http://download.mila-rizal.space/admin/downloads/%d", dl.ID)).
		AssertRedirect("https://download.mila-rizal.space/admin/downloads")
}
