package downloader

import (
	"context"
	"os/exec"
	"strings"
	"sync"
	"time"
)

type Config struct {
	YTDLPPath   string
	FFMPEGPath  string
	ProxyURL    string
	CookiesPath string
	StoragePath string
}

type Request struct {
	DownloadID    int64
	URL           string
	Quality       string
	MaxFileSizeMB int
	OutputDir     string
	OnProgress    func(percent int)
}

type Result struct {
	CanonicalURL    string
	Title           string
	AuthorHandle    string
	ThumbnailURL    string
	FilePath        string
	MimeType        string
	FileSizeBytes   int64
	DurationSeconds int
	Metadata        map[string]any
}

type Extractor interface {
	Slug() string
	Matches(rawURL string) bool
	Download(ctx context.Context, req Request) (Result, error)
}

type BinaryHealth struct {
	YTDLPAvailable  bool   `json:"ytdlp_available"`
	YTDLPVersion    string `json:"ytdlp_version"`
	FFMPEGAvailable bool   `json:"ffmpeg_available"`
	FFMPEGVersion   string `json:"ffmpeg_version"`
}

type Manager struct {
	cfg             Config
	extractors      []Extractor
	bySlug          map[string]Extractor
	healthMu        sync.Mutex
	cachedHealth    BinaryHealth
	healthCheckedAt time.Time
}

func NewManager(cfg Config, extractors ...Extractor) *Manager {
	bySlug := make(map[string]Extractor, len(extractors))
	for _, ext := range extractors {
		bySlug[ext.Slug()] = ext
	}

	return &Manager{
		cfg:        cfg,
		extractors: extractors,
		bySlug:     bySlug,
	}
}

func (m *Manager) StoragePath() string {
	if m.cfg.StoragePath == "" {
		return "storage/app/downloads"
	}

	return m.cfg.StoragePath
}

func (m *Manager) HasExtractor(slug string) bool {
	_, ok := m.bySlug[slug]
	return ok
}

func (m *Manager) Extractor(slug string) (Extractor, bool) {
	ext, ok := m.bySlug[slug]
	return ext, ok
}

func (m *Manager) Match(rawURL string) (Extractor, error) {
	if _, err := ValidateURL(rawURL); err != nil {
		return nil, err
	}

	for _, ext := range m.extractors {
		if ext.Matches(rawURL) {
			return ext, nil
		}
	}

	return nil, ErrUnsupportedPlatform
}

func (m *Manager) CheckBinaries(ctx context.Context) BinaryHealth {
	m.healthMu.Lock()
	if !m.healthCheckedAt.IsZero() && time.Since(m.healthCheckedAt) < 5*time.Minute {
		cached := m.cachedHealth
		m.healthMu.Unlock()
		return cached
	}
	m.healthMu.Unlock()

	var health BinaryHealth

	ytdlpBin := expandHomePath(m.cfg.YTDLPPath)
	if ytdlpBin == "" {
		ytdlpBin = "yt-dlp"
	}
	if version, ok := probeBinaryVersion(ctx, ytdlpBin, "--version"); ok {
		health.YTDLPAvailable = true
		health.YTDLPVersion = version
	}

	ffmpegBin := expandHomePath(m.cfg.FFMPEGPath)
	if ffmpegBin == "" {
		ffmpegBin = "ffmpeg"
	}
	if version, ok := probeBinaryVersion(ctx, ffmpegBin, "-version"); ok {
		health.FFMPEGAvailable = true
		health.FFMPEGVersion = version
	}

	m.healthMu.Lock()
	m.cachedHealth = health
	m.healthCheckedAt = time.Now()
	m.healthMu.Unlock()

	return health
}

func probeBinaryVersion(ctx context.Context, bin string, arg string) (string, bool) {
	probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	out, err := exec.CommandContext(probeCtx, bin, arg).Output()
	if err != nil {
		return "", false
	}

	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return strings.TrimSpace(line), true
}
