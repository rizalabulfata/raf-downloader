package telegram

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

func DefaultBotCommands() []BotCommand {
	return []BotCommand{
		{Command: "start", Description: "Show bot info and enabled platforms"},
		{Command: "help", Description: "Show available commands"},
		{Command: "download_x_video", Description: "Download an X/Twitter video"},
		{Command: "download_tiktok_video", Description: "Download a TikTok video without watermark"},
		{Command: "download_tiktok_story", Description: "Download a TikTok story (coming in Phase 7)"},
		{Command: "download", Description: "Auto-detect platform and download media"},
		{Command: "status", Description: "Check download status by ID"},
		{Command: "history", Description: "Show your last 5 downloads"},
	}
}
