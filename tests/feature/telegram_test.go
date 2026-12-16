package feature_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/urls"

	"app/database/factories"
	"app/jobs"
	"app/models"
	"app/services"
	"app/support/downloader"
	"app/support/telegram"
	"app/tests"
)

type sentMessage struct {
	chatID int64
	text   string
}

type sentVideo struct {
	chatID   int64
	filePath string
	caption  string
}

type fakeTelegramClient struct {
	configured     bool
	nextMsgID      int64
	messages       []sentMessage
	edits          []sentMessage
	videos         []sentVideo
	deleted        []int64
	syncedCommands []telegram.BotCommand
}

func (f *fakeTelegramClient) Configured() bool { return f.configured }

func (f *fakeTelegramClient) SendMessage(_ context.Context, chatID int64, text string) (int64, error) {
	f.nextMsgID++
	f.messages = append(f.messages, sentMessage{chatID: chatID, text: text})
	return f.nextMsgID, nil
}

func (f *fakeTelegramClient) EditMessageText(_ context.Context, chatID, _ int64, text string) error {
	f.edits = append(f.edits, sentMessage{chatID: chatID, text: text})
	return nil
}

func (f *fakeTelegramClient) DeleteMessage(_ context.Context, _ int64, messageID int64) error {
	f.deleted = append(f.deleted, messageID)
	return nil
}

func (f *fakeTelegramClient) SendVideo(_ context.Context, chatID int64, filePath, caption string) error {
	f.videos = append(f.videos, sentVideo{chatID: chatID, filePath: filePath, caption: caption})
	return nil
}

func (f *fakeTelegramClient) SetWebhook(context.Context, string, string) error { return nil }
func (f *fakeTelegramClient) GetWebhookInfo(context.Context) (telegram.WebhookInfo, error) {
	return telegram.WebhookInfo{}, nil
}
func (f *fakeTelegramClient) SetMyCommands(_ context.Context, cmds []telegram.BotCommand) error {
	f.syncedCommands = cmds
	return nil
}
func (f *fakeTelegramClient) GetUpdates(context.Context, int64, int) ([]telegram.Update, error) {
	return nil, nil
}

func TestTelegramWebhookSecretAndAccessControl(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"TELEGRAM_WEBHOOK_SECRET": "top-secret-token",
	}))
	client.Seed("platforms")
	fakeTG := &fakeTelegramClient{configured: true}
	services.From(client.Context()).Telegram = fakeTG
	queued := queuetest.New(client)

	payload := telegram.Update{
		UpdateID: 1001,
		Message: &telegram.Message{
			MessageID: 1,
			From:      &telegram.User{ID: 555001, FirstName: "Rizal", Username: "rizal"},
			Chat:      telegram.Chat{ID: 555001, Type: "private"},
			Text:      "/start",
		},
	}

	client.PostJSON("/api/telegram/webhook", payload).AssertUnauthorized()

	client.WithHeader("X-Telegram-Bot-Api-Secret-Token", "wrong").
		PostJSON("/api/telegram/webhook", payload).
		AssertUnauthorized()

	client.WithHeader("X-Telegram-Bot-Api-Secret-Token", "top-secret-token").
		PostJSON("/api/telegram/webhook", payload).
		AssertOK()

	if len(fakeTG.messages) != 1 || !strings.Contains(fakeTG.messages[0].text, "555001") {
		t.Fatalf("expected access notice containing 555001, got %+v", fakeTG.messages)
	}

	// Duplicate update_id is ignored.
	client.WithHeader("X-Telegram-Bot-Api-Secret-Token", "top-secret-token").
		PostJSON("/api/telegram/webhook", payload).
		AssertOK()
	if len(fakeTG.messages) != 1 {
		t.Fatalf("expected duplicate update_id to be ignored, got %d messages", len(fakeTG.messages))
	}

	// Unapproved user cannot queue downloads either.
	payload.UpdateID = 1002
	payload.Message.Text = "/download_x_video https://x.com/user/status/123"
	client.WithHeader("X-Telegram-Bot-Api-Secret-Token", "top-secret-token").
		PostJSON("/api/telegram/webhook", payload).
		AssertOK()

	queued.AssertNothingPushed()
	client.AssertDatabaseCount("downloads", 0)
}

func TestApprovedTelegramUserCanQueueAndRespectsQuota(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"TELEGRAM_WEBHOOK_SECRET": "top-secret-token",
	}))
	client.Seed("platforms")
	fakeTG := &fakeTelegramClient{configured: true}
	services.From(client.Context()).Telegram = fakeTG
	queued := queuetest.New(client)

	tgUser := client.Create(factories.TelegramUser.State(factories.AllowedTelegramUser), func(u *models.TelegramUser) {
		u.TelegramID = 777001
		u.DailyQuota = 1
	})

	update := telegram.Update{
		UpdateID: 2001,
		Message: &telegram.Message{
			MessageID: 10,
			From:      &telegram.User{ID: tgUser.TelegramID, FirstName: "Rizal"},
			Chat:      telegram.Chat{ID: tgUser.TelegramID, Type: "private"},
			Text:      "/download_x_video https://x.com/biduanssavers/status/2133030639243039067/video/1",
		},
	}

	client.WithHeader("X-Telegram-Bot-Api-Secret-Token", "top-secret-token").
		PostJSON("/api/telegram/webhook", update).
		AssertOK()

	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessDownload]) bool {
		return job.Job.DownloadID > 0
	})
	client.AssertDatabaseHas("downloads", db.Values{
		"telegram_user_id": tgUser.ID,
		"platform_slug":    models.PlatformXVideo,
		"requested_via":    models.SourceTelegram,
	})

	// Second request in same 24h hits daily_quota = 1.
	update.UpdateID = 2002
	client.WithHeader("X-Telegram-Bot-Api-Secret-Token", "top-secret-token").
		PostJSON("/api/telegram/webhook", update).
		AssertOK()

	client.AssertDatabaseCount("downloads", 1)
	if len(fakeTG.messages) != 2 || !strings.Contains(fakeTG.messages[1].text, "quota") {
		t.Fatalf("expected quota notice, got %+v", fakeTG.messages)
	}
}

func TestDeliverTelegramDownloadJobAndSignedFileRoute(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_KEY": "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"APP_URL": "https://example.test",
	}))
	client.Seed("settings")

	fakeTG := &fakeTelegramClient{configured: true}
	services.From(client.Context()).Telegram = fakeTG

	tgUser := client.Create(factories.TelegramUser.State(factories.AllowedTelegramUser))
	chatID := tgUser.TelegramID
	queuedMsgID := int64(42)

	tmpDir := t.TempDir()
	services.From(client.Context()).Downloader = downloader.NewManager(downloader.Config{StoragePath: tmpDir})
	smallPath := filepath.Join(tmpDir, "small.mp4")
	if err := os.WriteFile(smallPath, []byte("small-mp4"), 0o644); err != nil {
		t.Fatal(err)
	}
	smallSize := int64(len("small-mp4"))
	future := date.Now(client.Context()).Add(24 * time.Hour)

	smallDL := client.Create(factories.Download, func(d *models.Download) {
		d.TelegramUserID = &tgUser.ID
		d.TelegramChatID = &chatID
		d.TelegramMessageID = &queuedMsgID
		d.RequestedVia = models.SourceTelegram
		d.Status = models.StatusCompleted
		d.FilePath = &smallPath
		d.FileSizeBytes = &smallSize
		d.ExpiresAt = &future
	})

	client.Attempt(jobs.DeliverTelegramDownload{DownloadID: smallDL.ID}).AssertSucceeded()
	if len(fakeTG.videos) != 1 || fakeTG.videos[0].filePath != smallPath {
		t.Fatalf("expected video upload for small file, got %+v", fakeTG.videos)
	}

	// Over 50 MB sends expiring signed link.
	largeSize := int64(60 * 1024 * 1024)
	largeDL := client.Create(factories.Download, func(d *models.Download) {
		d.TelegramUserID = &tgUser.ID
		d.TelegramChatID = &chatID
		d.TelegramMessageID = &queuedMsgID
		d.RequestedVia = models.SourceTelegram
		d.Status = models.StatusCompleted
		d.FilePath = &smallPath
		d.FileSizeBytes = &largeSize
		d.ExpiresAt = &future
	})

	client.Attempt(jobs.DeliverTelegramDownload{DownloadID: largeDL.ID}).AssertSucceeded()
	if len(fakeTG.edits) == 0 || !strings.Contains(fakeTG.edits[0].text, "/files/") {
		t.Fatalf("expected signed URL edit for large file, got %+v", fakeTG.edits)
	}

	// Revoked user receives nothing.
	tgUser.IsAllowed = false
	if err := model.Save(client.Context(), &tgUser); err != nil {
		t.Fatal(err)
	}
	revokedDL := client.Create(factories.Download, func(d *models.Download) {
		d.TelegramUserID = &tgUser.ID
		d.TelegramChatID = &chatID
		d.RequestedVia = models.SourceTelegram
		d.Status = models.StatusCompleted
		d.FilePath = &smallPath
		d.FileSizeBytes = &smallSize
		d.ExpiresAt = &future
	})
	client.Attempt(jobs.DeliverTelegramDownload{DownloadID: revokedDL.ID}).AssertSucceeded()
	if len(fakeTG.videos) != 1 {
		t.Fatalf("expected no video sent for revoked user, got %d", len(fakeTG.videos))
	}

	// Signed URL validation on GET /files/{download}.
	signedURL, err := urls.TemporarySignedRouteUntil(client.Context(), "files.show", future, "download", smallDL.ID)
	if err != nil {
		t.Fatal(err)
	}
	client.Get(signedURL).AssertOK()
	client.Get(signedURL + "tampered").AssertForbidden()

	client.Travel(25 * time.Hour)
	client.Get(signedURL).AssertForbidden()
}

func TestAdminCanApproveTelegramUser(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User.State(factories.Admin))
	tgUser := client.Create(factories.TelegramUser)

	client.ActingAs(&adminUser).
		Get("/admin/telegram").
		AssertOK().
		AssertInertia("Admin/Telegram/Index")

	client.ActingAs(&adminUser).
		From("/admin/telegram").
		PatchJSON(fmt.Sprintf("/admin/telegram/users/%d", tgUser.ID), map[string]any{
			"is_allowed":  true,
			"daily_quota": 50,
		}).
		AssertRedirect("/admin/telegram")

	client.AssertDatabaseHas("telegram_users", db.Values{
		"id":          tgUser.ID,
		"is_allowed":  true,
		"daily_quota": 50,
	})
}

func TestAdminCanUpdateTelegramCommands(t *testing.T) {
	client := tests.New(t)
	adminUser := client.Create(factories.User.State(factories.Admin))
	fakeTG := &fakeTelegramClient{configured: true}
	services.From(client.Context()).Telegram = fakeTG

	validPayload := map[string]any{
		"download_x_video":      "x_save",
		"download_tiktok_video": "tt_save",
		"download_tiktok_story": "tts_save",
		"download_instagram":    "ig_save",
		"download_youtube":      "yt_save",
		"download":              "dl",
		"status":                "st",
		"history":               "hist",
	}

	client.ActingAs(&adminUser).
		From("/admin/telegram").
		PatchJSON("/admin/telegram/commands", validPayload).
		AssertRedirect("/admin/telegram")

	if len(fakeTG.syncedCommands) == 0 {
		t.Fatal("expected SetMyCommands to be called with updated commands")
	}

	foundIG := false
	for _, cmd := range fakeTG.syncedCommands {
		if cmd.Command == "ig_save" {
			foundIG = true
			break
		}
	}
	if !foundIG {
		t.Fatalf("expected synced commands to include ig_save, got %+v", fakeTG.syncedCommands)
	}

	saved, err := models.GetStringMapSetting(client.Context(), models.SettingTelegramCommands)
	if err != nil {
		t.Fatal(err)
	}
	if saved[telegram.CmdDownloadInstagram] != "ig_save" || saved[telegram.CmdDownloadYouTube] != "yt_save" {
		t.Fatalf("unexpected saved commands map: %+v", saved)
	}

	reservedPayload := map[string]any{
		"download_x_video":      "start",
		"download_tiktok_video": "tt_save",
		"download_tiktok_story": "tts_save",
		"download_instagram":    "ig_save",
		"download_youtube":      "yt_save",
		"download":              "dl",
		"status":                "st",
		"history":               "hist",
	}
	client.ActingAs(&adminUser).
		From("/admin/telegram").
		PatchJSON("/admin/telegram/commands", reservedPayload).
		AssertUnprocessable()

	duplicatePayload := map[string]any{
		"download_x_video":      "same_cmd",
		"download_tiktok_video": "same_cmd",
		"download_tiktok_story": "tts_save",
		"download_instagram":    "ig_save",
		"download_youtube":      "yt_save",
		"download":              "dl",
		"status":                "st",
		"history":               "hist",
	}
	client.ActingAs(&adminUser).
		From("/admin/telegram").
		PatchJSON("/admin/telegram/commands", duplicatePayload).
		AssertUnprocessable()
}

func TestPhase7PlatformsQueueViaTelegramWhenEnabled(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"TELEGRAM_WEBHOOK_SECRET": "top-secret-token",
	}))
	client.Seed("platforms")
	fakeTG := &fakeTelegramClient{configured: true}
	services.From(client.Context()).Telegram = fakeTG
	queued := queuetest.New(client)

	tgUser := client.Create(factories.TelegramUser.State(factories.AllowedTelegramUser), func(u *models.TelegramUser) {
		u.TelegramID = 888001
		u.DailyQuota = 10
	})

	sendUpdate := func(updateID int64, text string) {
		update := telegram.Update{
			UpdateID: updateID,
			Message: &telegram.Message{
				MessageID: updateID,
				From:      &telegram.User{ID: tgUser.TelegramID, FirstName: "Rizal"},
				Chat:      telegram.Chat{ID: tgUser.TelegramID, Type: "private"},
				Text:      text,
			},
		}
		client.WithHeader("X-Telegram-Bot-Api-Secret-Token", "top-secret-token").
			PostJSON("/api/telegram/webhook", update).
			AssertOK()
	}

	// Disabled by default: Instagram should be rejected.
	sendUpdate(3001, "/download_instagram https://www.instagram.com/reel/C123456/")
	client.AssertDatabaseCount("downloads", 0)
	if len(fakeTG.messages) != 1 || !strings.Contains(strings.ToLower(fakeTG.messages[0].text), "disabled") {
		t.Fatalf("expected disabled platform notice, got %+v", fakeTG.messages)
	}

	// Enable Phase 7 platforms.
	for _, slug := range []string{models.PlatformTikTokStory, models.PlatformInstagramReel, models.PlatformYouTubeVideo} {
		p, err := model.Query[models.Platform]().WhereEq("slug", slug).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		p.Enabled = true
		if err := model.Save(client.Context(), &p); err != nil {
			t.Fatal(err)
		}
	}

	sendUpdate(3002, "/download_tiktok_story https://www.tiktok.com/@artum8.9/story/7718617083684195592")
	sendUpdate(3003, "/ig https://www.instagram.com/reel/C123456/")
	sendUpdate(3004, "/yt https://youtu.be/dQw4w9WgXcQ")

	client.AssertDatabaseCount("downloads", 3)
	client.AssertDatabaseHas("downloads", db.Values{
		"telegram_user_id": tgUser.ID,
		"platform_slug":    models.PlatformTikTokStory,
	})
	client.AssertDatabaseHas("downloads", db.Values{
		"telegram_user_id": tgUser.ID,
		"platform_slug":    models.PlatformInstagramReel,
	})
	client.AssertDatabaseHas("downloads", db.Values{
		"telegram_user_id": tgUser.ID,
		"platform_slug":    models.PlatformYouTubeVideo,
	})
	queued.AssertPushed(func(job queuetest.Job[jobs.ProcessDownload]) bool {
		return job.Job.DownloadID > 0
	})
}
