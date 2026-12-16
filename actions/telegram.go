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

func EffectiveTelegramCommands(ctx context.Context) map[string]string {
	merged := telegram.DefaultCommandNames()
	saved, err := models.GetStringMapSetting(ctx, models.SettingTelegramCommands)
	if err != nil {
		return merged
	}

	for key, val := range saved {
		if _, exists := merged[key]; exists && telegram.ValidateCommandName(val) {
			merged[key] = val
		}
	}

	return merged
}

func HandleTelegramUpdate(ctx context.Context, update telegram.Update) error {
	if update.UpdateID == 0 {
		return nil
	}

	res, err := db.Exec(
		ctx,
		"INSERT INTO telegram_updates (update_id, created_at) VALUES (?, ?) ON CONFLICT (update_id) DO NOTHING",
		update.UpdateID,
		date.Now(ctx),
	)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return nil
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

	cmdMap := EffectiveTelegramCommands(ctx)
	cmd, ok := telegram.ParseCommandWithMap(update.Message.Text, cmdMap)
	if !ok {
		_, err := tg.SendMessage(ctx, chatID, "Send /help to see supported commands.")
		return err
	}

	switch cmd.Name {
	case "start", "help":
		return replyTelegramHelp(ctx, tg, chatID, cmdMap)
	case telegram.CmdDownloadXVideo:
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, models.PlatformXVideo, cmd.Arg)
	case telegram.CmdDownloadTikTokVideo:
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, models.PlatformTikTokVideo, cmd.Arg)
	case telegram.CmdDownloadTikTokStory:
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, models.PlatformTikTokStory, cmd.Arg)
	case telegram.CmdDownloadInstagram:
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, models.PlatformInstagramReel, cmd.Arg)
	case telegram.CmdDownloadYouTube:
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, models.PlatformYouTubeVideo, cmd.Arg)
	case telegram.CmdDownload:
		return handleTelegramDownload(ctx, tg, &tgUser, chatID, "", cmd.Arg)
	case telegram.CmdStatus:
		return replyTelegramStatus(ctx, tg, &tgUser, chatID, cmd.Arg)
	case telegram.CmdHistory:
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

func replyTelegramHelp(ctx context.Context, tg telegram.Client, chatID int64, cmdMap map[string]string) error {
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
			"/%s <url>\n"+
			"/%s <url>\n"+
			"/%s <url>\n"+
			"/%s <url>\n"+
			"/%s <url>\n"+
			"/%s <url>\n"+
			"/%s <id>\n"+
			"/%s",
		enabledList,
		cmdMap[telegram.CmdDownloadXVideo],
		cmdMap[telegram.CmdDownloadTikTokVideo],
		cmdMap[telegram.CmdDownloadTikTokStory],
		cmdMap[telegram.CmdDownloadInstagram],
		cmdMap[telegram.CmdDownloadYouTube],
		cmdMap[telegram.CmdDownload],
		cmdMap[telegram.CmdStatus],
		cmdMap[telegram.CmdHistory],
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
			_, sendErr := tg.SendMessage(ctx, chatID, "Invalid URL. Send an HTTPS TikTok, X/Twitter, Instagram, or YouTube link.")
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
