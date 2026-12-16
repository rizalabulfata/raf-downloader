package telegram

import "regexp"

type Update struct {
	UpdateID int64    `json:"update_id"`
	Message  *Message `json:"message,omitempty"`
}

type Message struct {
	MessageID int64  `json:"message_id"`
	From      *User  `json:"from,omitempty"`
	Chat      Chat   `json:"chat"`
	Text      string `json:"text,omitempty"`
}

type Chat struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
}

type User struct {
	ID        int64  `json:"id"`
	IsBot     bool   `json:"is_bot"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Username  string `json:"username,omitempty"`
}

type WebhookInfo struct {
	URL                  string `json:"url"`
	HasCustomCertificate bool   `json:"has_custom_certificate"`
	PendingUpdateCount   int    `json:"pending_update_count"`
	LastErrorMessage     string `json:"last_error_message,omitempty"`
}

type BotCommand struct {
	Command     string `json:"command"`
	Description string `json:"description"`
}

const (
	CmdDownloadXVideo      = "download_x_video"
	CmdDownloadTikTokVideo = "download_tiktok_video"
	CmdDownloadTikTokStory = "download_tiktok_story"
	CmdDownloadInstagram   = "download_instagram"
	CmdDownloadYouTube     = "download_youtube"
	CmdDownload            = "download"
	CmdStatus              = "status"
	CmdHistory             = "history"
)

var commandOrder = []struct {
	Key         string
	Description string
}{
	{CmdDownloadXVideo, "Download an X/Twitter video"},
	{CmdDownloadTikTokVideo, "Download a TikTok video without watermark"},
	{CmdDownloadTikTokStory, "Download a TikTok story"},
	{CmdDownloadInstagram, "Download an Instagram reel, post, or story"},
	{CmdDownloadYouTube, "Download a YouTube video or short"},
	{CmdDownload, "Auto-detect platform and download media"},
	{CmdStatus, "Check download status by ID"},
	{CmdHistory, "Show your last 5 downloads"},
}

var validCommandNameRe = regexp.MustCompile(`^[a-z0-9_]{1,32}$`)

func DefaultCommandNames() map[string]string {
	out := make(map[string]string, len(commandOrder))
	for _, item := range commandOrder {
		out[item.Key] = item.Key
	}

	return out
}

func ValidateCommandName(name string) bool {
	if name == "start" || name == "help" {
		return false
	}

	return validCommandNameRe.MatchString(name)
}

func BuildBotCommands(custom map[string]string) []BotCommand {
	commands := []BotCommand{
		{Command: "start", Description: "Show bot info and enabled platforms"},
		{Command: "help", Description: "Show available commands"},
	}

	for _, item := range commandOrder {
		name := item.Key
		if v, ok := custom[item.Key]; ok && ValidateCommandName(v) {
			name = v
		}
		commands = append(commands, BotCommand{
			Command:     name,
			Description: item.Description,
		})
	}

	return commands
}

func DefaultBotCommands() []BotCommand {
	return BuildBotCommands(nil)
}
