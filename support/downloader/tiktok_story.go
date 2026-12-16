package downloader

import (
	"context"

	"app/models"
)

type TikTokStoryExtractor struct {
	cfg Config
}

func NewTikTokStoryExtractor(cfg Config) *TikTokStoryExtractor {
	return &TikTokStoryExtractor{cfg: cfg}
}

func (*TikTokStoryExtractor) Slug() string {
	return models.PlatformTikTokStory
}

func (*TikTokStoryExtractor) Matches(rawURL string) bool {
	return MatchesTikTokStory(rawURL)
}

func (e *TikTokStoryExtractor) Download(ctx context.Context, req Request) (Result, error) {
	const format = "b[vcodec^=h264][acodec!=none][format_note!=watermarked]/b[vcodec^=avc][acodec!=none][format_note!=watermarked]/b[format_note!=watermarked]"
	return runYTDLP(ctx, e.cfg, req, format, "--impersonate", "chrome")
}
