package downloader

import (
	"context"

	"app/models"
)

type TikTokVideoExtractor struct {
	cfg Config
}

func NewTikTokVideoExtractor(cfg Config) *TikTokVideoExtractor {
	return &TikTokVideoExtractor{cfg: cfg}
}

func (*TikTokVideoExtractor) Slug() string {
	return models.PlatformTikTokVideo
}

func (*TikTokVideoExtractor) Matches(rawURL string) bool {
	return MatchesTikTokVideo(rawURL)
}

func (e *TikTokVideoExtractor) Download(ctx context.Context, req Request) (Result, error) {
	const format = "b[vcodec^=h264][acodec!=none][format_note!=watermarked]/b[vcodec^=avc][acodec!=none][format_note!=watermarked]/b[format_note!=watermarked]"
	return runYTDLP(ctx, e.cfg, req, format, "--impersonate", "chrome")
}
