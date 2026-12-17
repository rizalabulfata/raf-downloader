package downloader

import (
	"context"

	"app/models"
)

type InstagramExtractor struct {
	cfg Config
}

func NewInstagramExtractor(cfg Config) *InstagramExtractor {
	return &InstagramExtractor{cfg: cfg}
}

func (*InstagramExtractor) Slug() string {
	return models.PlatformInstagramReel
}

func (*InstagramExtractor) Matches(rawURL string) bool {
	return MatchesInstagram(rawURL)
}

func (e *InstagramExtractor) Download(ctx context.Context, req Request) (Result, error) {
	const format = "bv*[ext=mp4]+ba[ext=m4a]/bv*+ba/b[ext=mp4]/b"
	return runYTDLP(ctx, e.cfg, req, format)
}
