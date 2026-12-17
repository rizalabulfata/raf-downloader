package models

import (
	"time"

	"go.laravel.com/db"
)

const (
	StatusQueued     = "queued"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusFailed     = "failed"
)

const (
	SourceWeb      = "web"
	SourceTelegram = "telegram"
	SourceAPI      = "api"
)

type Download struct {
	ID                int64                   `json:"id"`
	UserID            *int64                  `json:"user_id"`
	TelegramUserID    *int64                  `json:"telegram_user_id"`
	PlatformSlug      string                  `json:"platform_slug"`
	SourceURL         string                  `json:"source_url"`
	CanonicalURL      *string                 `json:"canonical_url"`
	Title             *string                 `json:"title"`
	AuthorHandle      *string                 `json:"author_handle"`
	ThumbnailURL      *string                 `json:"thumbnail_url"`
	ThumbnailPath     *string                 `json:"thumbnail_path"`
	Status            string                  `json:"status" db:",default"`
	Progress          int                     `json:"progress" db:",default"`
	RequestedVia      string                  `json:"requested_via" db:",default"`
	Quality           string                  `json:"quality" db:",default"`
	FilePath          *string                 `json:"file_path"`
	FileSizeBytes     *int64                  `json:"file_size_bytes"`
	MimeType          *string                 `json:"mime_type"`
	DurationSeconds   *int                    `json:"duration_seconds"`
	TelegramChatID    *int64                  `json:"telegram_chat_id"`
	TelegramMessageID *int64                  `json:"telegram_message_id"`
	DeliveredAt       *time.Time              `json:"delivered_at"`
	DeliveryError     *string                 `json:"delivery_error"`
	Metadata          db.JSON[map[string]any] `json:"metadata" db:",default"`
	ErrorMessage      *string                 `json:"error_message"`
	StartedAt         *time.Time              `json:"started_at"`
	CompletedAt       *time.Time              `json:"completed_at"`
	ExpiresAt         *time.Time              `json:"expires_at"`
	DeletedAt         *time.Time              `json:"deleted_at"`
	CreatedAt         time.Time               `json:"created_at"`
	UpdatedAt         time.Time               `json:"updated_at"`

	User         *User         `json:"user,omitzero" model:"belongs_to"`
	TelegramUser *TelegramUser `json:"telegram_user,omitzero" model:"belongs_to"`
}

func (d Download) IsExpired(now time.Time) bool {
	return d.ExpiresAt != nil && now.After(*d.ExpiresAt)
}
