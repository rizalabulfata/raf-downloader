package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/support/downloader"
	"app/support/telegram"
)

func HandleTelegramUpdate(ctx context.Context, update telegram.Update) error {
	if update.UpdateID == 0 {
		return nil
	}

	seen, err := db.Table("telegram_updates").
		WhereEq("update_id", update.UpdateID).
		Exists(ctx)
	if err != nil {
		return err
	}
	if seen {
		return nil
	}

	if err := db.Table("telegram_updates").Insert(ctx, db.Values{
		"update_id":  update.UpdateID,
		"created_at": date.Now(ctx),
	}); err != nil {
		return err
	}

	if update.Message == nil || update.Message.From == nil || update.Message.Chat.Type != "private" {
		return nil
	}

	tgUser, err := upsertTelegramUser(ctx, update.Message.From)
	if err != nil {
		return err
	}

	tg := services.From(ctx).Telegram
	chatID := update.Message.Chat.ID

	if !tgUser.IsAllowed {
		_, err := tg.SendMessage(ctx, chatID, fmt.Sprintf(
			"Access required. Share your Telegram ID with an admin for approval: %d",
			tgUser.TelegramID,
		))
		return err
	}

	cmd, ok := telegram.ParseCommand(update.Message.Text)
	if !ok {
		_, err := tg.SendMessage(ctx, chatID, "Send /help to see supported commands.")
		return err
	}

	switch cmd.Name {
	case "start", "help":
		return replyTelegramHelp(ctx, tg, chatID)
	case "download_tiktok_story":
		_, err := tg.SendMessage(ctx, chatID, "TikTok stories are not yet supported.")
		return err
	case "download_x_video":
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, models.PlatformXVideo, cmd.Arg)
	case "download_tiktok_video":
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, models.PlatformTikTokVideo, cmd.Arg)
	case "download":
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, "", cmd.Arg)
	case "status":
		return replyTelegramStatus(ctx, tg, &tgUser, chatID, cmd.Arg)
	case "history":
		return replyTelegramHistory(ctx, tg, &tgUser, chatID)
	default:
		_, err := tg.SendMessage(ctx, chatID, "Unknown command. Send /help for supported commands.")
		return err
	}
}

func upsertTelegramUser(ctx context.Context, from *telegram.User) (models.TelegramUser, error) {
	now := date.Now(ctx)

	var username *string
	if from.Username != "" {
		u := from.Username
		username = &u
	}
	var lastName *string
	if from.LastName != "" {
		l := from.LastName
		lastName = &l
	}

	existing, err := model.Query[models.TelegramUser]().
		WhereEq("telegram_id", from.ID).
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		user := models.TelegramUser{
			TelegramID:   from.ID,
			Username:     username,
			FirstName:    from.FirstName,
			LastName:     lastName,
			IsAllowed:    false,
			DailyQuota:   20,
			LastActiveAt: &now,
		}
		if err := model.Create(ctx, &user); err != nil {
			return models.TelegramUser{}, err
		}
		return user, nil
	}
	if err != nil {
		return models.TelegramUser{}, err
	}

	existing.Username = username
	existing.FirstName = from.FirstName
	existing.LastName = lastName
	existing.LastActiveAt = &now

	if err := model.Save(ctx, &existing); err != nil {
		return models.TelegramUser{}, err
	}

	return existing, nil
}

func replyTelegramHelp(ctx context.Context, tg telegram.Client, chatID int64) error {
	platforms, err := model.Query[models.Platform]().
		WhereEq("enabled", true).
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return err
	}

	names := make([]string, 0, len(platforms))
	for _, p := range platforms {
		names = append(names, p.Name)
	}
	enabledList := "None"
	if len(names) > 0 {
		enabledList = strings.Join(names, ", ")
	}

	msg := fmt.Sprintf(
		"Enabled platforms: %s\n\nCommands:\n"+
			"/download_x_video <url> (or /x)\n"+
			"/download_tiktok_video <url> (or /tt)\n"+
			"/download <url>\n"+
			"/status <id>\n"+
			"/history",
		enabledList,
	)

	_, err = tg.SendMessage(ctx, chatID, msg)
	return err
}

func handleTelegramDownload(ctx context.Context, tg telegram.Client, tgUser *models.TelegramUser, chatID int64, platformSlug, rawURL string) error {
	if strings.TrimSpace(rawURL) == "" {
		_, err := tg.SendMessage(ctx, chatID, "Please provide a URL after the command.")
		return err
	}

	dl, err := QueueDownload(ctx, QueueDownloadParams{
		TelegramUserID: &tgUser.ID,
		TelegramChatID: &chatID,
		PlatformSlug:   platformSlug,
		SourceURL:      rawURL,
		RequestedVia:   models.SourceTelegram,
	})
	if err != nil {
		switch {
		case errors.Is(err, downloader.ErrInvalidURL):
			_, sendErr := tg.SendMessage(ctx, chatID, "Invalid URL. Send an HTTPS TikTok or X/Twitter video link.")
			return sendErr
		case errors.Is(err, downloader.ErrUnsupportedPlatform):
			_, sendErr := tg.SendMessage(ctx, chatID, "No enabled extractor supports this URL.")
			return sendErr
		case errors.Is(err, ErrPlatformDisabled):
			_, sendErr := tg.SendMessage(ctx, chatID, "This platform is currently disabled.")
			return sendErr
		case errors.Is(err, ErrQuotaExceeded):
			_, sendErr := tg.SendMessage(ctx, chatID, "Daily download quota reached. Try again later.")
			return sendErr
		default:
			return err
		}
	}

	msgID, sendErr := tg.SendMessage(ctx, chatID, fmt.Sprintf("Queued (#%d). Downloading...", dl.ID))
	if sendErr == nil && msgID > 0 {
		dl.TelegramMessageID = &msgID
		_ = model.Save(ctx, &dl)
	}

	return DispatchDownload(ctx, dl.ID)
}

func replyTelegramStatus(ctx context.Context, tg telegram.Client, tgUser *models.TelegramUser, chatID int64, rawID string) error {
	id, err := strconv.ParseInt(strings.TrimSpace(rawID), 10, 64)
	if err != nil || id <= 0 {
		_, sendErr := tg.SendMessage(ctx, chatID, "Usage: /status <id>")
		return sendErr
	}

	dl, err := model.Query[models.Download]().
		WhereEq("id", id).
		WhereEq("telegram_user_id", tgUser.ID).
		WhereNull("deleted_at").
		First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		_, sendErr := tg.SendMessage(ctx, chatID, "Download not found.")
		return sendErr
	}
	if err != nil {
		return err
	}

	text := fmt.Sprintf("Download #%d: %s (%s)", dl.ID, dl.Status, dl.PlatformSlug)
	if dl.ErrorMessage != nil && *dl.ErrorMessage != "" {
		text += "\nError: " + *dl.ErrorMessage
	}

	_, sendErr := tg.SendMessage(ctx, chatID, text)
	return sendErr
}

func replyTelegramHistory(ctx context.Context, tg telegram.Client, tgUser *models.TelegramUser, chatID int64) error {
	list, err := model.Query[models.Download]().
		WhereEq("telegram_user_id", tgUser.ID).
		WhereNull("deleted_at").
		Latest("created_at").
		OrderByDesc("id").
		Limit(5).
		Get(ctx)
	if err != nil {
		return err
	}

	if len(list) == 0 {
		_, sendErr := tg.SendMessage(ctx, chatID, "You have no downloads yet.")
		return sendErr
	}

	lines := make([]string, 0, len(list))
	for _, item := range list {
		lines = append(lines, fmt.Sprintf("#%d [%s] %s", item.ID, item.Status, item.PlatformSlug))
	}

	_, sendErr := tg.SendMessage(ctx, chatID, "Recent downloads:\n"+strings.Join(lines, "\n"))
	return sendErr
}
