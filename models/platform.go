package models

import (
	"time"

	"go.laravel.com/db"
)

const (
	PlatformTikTokVideo   = "tiktok_video"
	PlatformTikTokStory   = "tiktok_story"
	PlatformXVideo        = "x_video"
	PlatformInstagramReel = "instagram_reel"
	PlatformYouTubeVideo  = "youtube_video"
)

type Platform struct {
	ID                 int64                   `json:"id"`
	Slug               string                  `json:"slug"`
	Name               string                  `json:"name"`
	Enabled            bool                    `json:"enabled" db:",default"`
	ExtractorDriver    string                  `json:"extractor_driver" db:",default"`
	MaxQuality         string                  `json:"max_quality" db:",default"`
	RateLimitPerMinute int                     `json:"rate_limit_per_minute" db:",default"`
	Config             db.JSON[map[string]any] `json:"config" db:",default"`
	CreatedAt          time.Time               `json:"created_at"`
	UpdatedAt          time.Time               `json:"updated_at"`
}
