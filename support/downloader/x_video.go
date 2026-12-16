package downloader

import (
	"context"

	"app/models"
)

type XVideoExtractor struct {
	cfg Config
}

func NewXVideoExtractor(cfg Config) *XVideoExtractor {
	return &XVideoExtractor{cfg: cfg}
}

func (*XVideoExtractor) Slug() string {
	return models.PlatformXVideo
}

func (*XVideoExtractor) Matches(rawURL string) bool {
	return MatchesXVideo(rawURL)
}

func (e *XVideoExtractor) Download(ctx context.Context, req Request) (Result, error) {
	const format = "bv*[ext=mp4]+ba[ext=m4a]/b[ext=mp4]/b"
	return runYTDLP(ctx, e.cfg, req, format)
}
