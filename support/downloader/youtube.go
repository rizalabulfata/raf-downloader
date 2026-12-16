package downloader

import (
	"context"

	"app/models"
)

type YouTubeExtractor struct {
	cfg Config
}

func NewYouTubeExtractor(cfg Config) *YouTubeExtractor {
	return &YouTubeExtractor{cfg: cfg}
}

func (*YouTubeExtractor) Slug() string {
	return models.PlatformYouTubeVideo
}

func (*YouTubeExtractor) Matches(rawURL string) bool {
	return MatchesYouTube(rawURL)
}

func (e *YouTubeExtractor) Download(ctx context.Context, req Request) (Result, error) {
	format := youtubeFormatForQuality(req.Quality)
	return runYTDLP(ctx, e.cfg, req, format)
}

func youtubeFormatForQuality(quality string) string {
	switch quality {
	case "1080p":
		return "bv*[height<=1080][vcodec^=avc1][ext=mp4]+ba[ext=m4a]/b[height<=1080][ext=mp4]/b[ext=mp4]/b"
	case "720p":
		return "bv*[height<=720][vcodec^=avc1][ext=mp4]+ba[ext=m4a]/b[height<=720][ext=mp4]/b[ext=mp4]/b"
	case "540p":
		return "bv*[height<=540][vcodec^=avc1][ext=mp4]+ba[ext=m4a]/b[height<=540][ext=mp4]/b[ext=mp4]/b"
	default:
		return "bv*[vcodec^=avc1][ext=mp4]+ba[ext=m4a]/b[ext=mp4]/b"
	}
}
