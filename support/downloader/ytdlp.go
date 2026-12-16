package downloader

import (
	"context"
	"encoding/json"
	"fmt"
	"mime"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type ytdlpInfo struct {
	WebpageURL string  `json:"webpage_url"`
	Title      string  `json:"title"`
	UploaderID string  `json:"uploader_id"`
	Uploader   string  `json:"uploader"`
	Thumbnail  string  `json:"thumbnail"`
	Duration   float64 `json:"duration"`
	Ext        string  `json:"ext"`
}

func runYTDLP(ctx context.Context, cfg Config, req Request, format string, extraArgs ...string) (Result, error) {
	outputDir := req.OutputDir
	if outputDir == "" {
		outputDir = cfg.StoragePath
	}
	if outputDir == "" {
		outputDir = "storage/app/downloads"
	}

	jobDir := filepath.Join(outputDir, strconv.FormatInt(req.DownloadID, 10))
	if err := os.MkdirAll(jobDir, 0o755); err != nil {
		return Result{}, fmt.Errorf("create download directory: %w", err)
	}

	ytdlpBin := cfg.YTDLPPath
	if ytdlpBin == "" {
		ytdlpBin = "yt-dlp"
	}

	args := []string{
		"--ignore-config",
		"--use-extractors", "default,-generic",
		"--no-playlist",
		"--write-info-json",
		"--merge-output-format", "mp4",
	}

	if cfg.FFMPEGPath != "" {
		args = append(args, "--ffmpeg-location", cfg.FFMPEGPath)
	}
	if req.MaxFileSizeMB > 0 {
		args = append(args, "--max-filesize", fmt.Sprintf("%dM", req.MaxFileSizeMB))
	}
	if cfg.ProxyURL != "" {
		args = append(args, "--proxy", cfg.ProxyURL)
	}
	if cfg.CookiesPath != "" {
		args = append(args, "--cookies", cfg.CookiesPath)
	}

	args = append(args, extraArgs...)
	args = append(args,
		"-f", format,
		"-o", filepath.Join(jobDir, "%(id)s.%(ext)s"),
		"--", req.URL,
	)

	cmd := exec.CommandContext(ctx, ytdlpBin, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return Result{}, fmt.Errorf("yt-dlp failed: %w: %s", err, trimOutput(output))
	}

	mediaPath, infoPath, err := findJobOutputs(jobDir)
	if err != nil {
		return Result{}, err
	}

	var result Result
	result.FilePath = mediaPath

	if infoPath != "" {
		rawInfo, err := os.ReadFile(infoPath)
		if err == nil {
			var info ytdlpInfo
			if json.Unmarshal(rawInfo, &info) == nil {
				result.CanonicalURL = info.WebpageURL
				result.Title = info.Title
				result.ThumbnailURL = info.Thumbnail
				result.DurationSeconds = int(info.Duration)
				if info.UploaderID != "" {
					result.AuthorHandle = info.UploaderID
				} else {
					result.AuthorHandle = info.Uploader
				}
			}

			var rawMap map[string]any
			if json.Unmarshal(rawInfo, &rawMap) == nil {
				delete(rawMap, "formats")
				delete(rawMap, "thumbnails")
				delete(rawMap, "automatic_captions")
				result.Metadata = rawMap
			}
		}
		_ = os.Remove(infoPath)
	}

	stat, err := os.Stat(mediaPath)
	if err != nil {
		return Result{}, fmt.Errorf("stat downloaded media: %w", err)
	}
	result.FileSizeBytes = stat.Size()

	if req.MaxFileSizeMB > 0 && result.FileSizeBytes > int64(req.MaxFileSizeMB)*1024*1024 {
		_ = os.Remove(mediaPath)
		return Result{}, fmt.Errorf("downloaded file exceeds %d MB limit", req.MaxFileSizeMB)
	}

	ext := strings.ToLower(filepath.Ext(mediaPath))
	if ext == ".mp4" {
		result.MimeType = "video/mp4"
	} else if detected := mime.TypeByExtension(ext); detected != "" {
		result.MimeType = detected
	} else {
		result.MimeType = "application/octet-stream"
	}

	return result, nil
}

func findJobOutputs(jobDir string) (mediaPath string, infoPath string, err error) {
	entries, err := os.ReadDir(jobDir)
	if err != nil {
		return "", "", fmt.Errorf("read job output directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		name := entry.Name()
		fullPath := filepath.Join(jobDir, name)
		if strings.HasSuffix(name, ".info.json") {
			infoPath = fullPath
			continue
		}
		if strings.HasSuffix(name, ".part") || strings.HasSuffix(name, ".ytdl") {
			continue
		}
		if mediaPath == "" {
			mediaPath = fullPath
		}
	}

	if mediaPath == "" {
		return "", infoPath, fmt.Errorf("yt-dlp completed without producing a media file")
	}

	return mediaPath, infoPath, nil
}

func trimOutput(out []byte) string {
	text := strings.TrimSpace(string(out))
	if len(text) <= 500 {
		return text
	}

	return text[len(text)-500:]
}
