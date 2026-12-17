package downloader

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"mime"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

var fragmentSuffixRe = regexp.MustCompile(`\.f[0-9a-zA-Z_-]+\.[^.]+$`)

func expandHomePath(p string) string {
	trimmed := strings.TrimSpace(p)
	if trimmed == "~" || strings.HasPrefix(trimmed, "~/") {
		home, err := os.UserHomeDir()
		if err == nil && home != "" {
			if trimmed == "~" {
				return home
			}
			return filepath.Join(home, trimmed[2:])
		}
	}

	return trimmed
}

func resolveFFMPEGPath(configured string) (string, error) {
	bin := expandHomePath(configured)
	if bin == "" {
		bin = "ffmpeg"
	}

	resolved, err := exec.LookPath(bin)
	if err != nil {
		return "", fmt.Errorf("ffmpeg binary not found (%s): %w", bin, err)
	}

	abs, err := filepath.Abs(resolved)
	if err == nil {
		return abs, nil
	}

	return resolved, nil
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

	ytdlpBin := expandHomePath(cfg.YTDLPPath)
	if ytdlpBin == "" {
		ytdlpBin = "yt-dlp"
	}

	ffmpegPath, err := resolveFFMPEGPath(cfg.FFMPEGPath)
	if err != nil {
		return Result{}, err
	}

	args := []string{
		"--ignore-config",
		"--use-extractors", "default,-generic",
		"--no-playlist",
		"--newline",
		"--progress-template", "download:PROGRESS:%(progress._percent_str)s",
		"--write-info-json",
		"--merge-output-format", "mp4",
		"--ffmpeg-location", ffmpegPath,
	}

	if req.MaxFileSizeMB > 0 {
		args = append(args, "--max-filesize", fmt.Sprintf("%dM", req.MaxFileSizeMB))
	}
	if cfg.ProxyURL != "" {
		args = append(args, "--proxy", cfg.ProxyURL)
	}
	if cfg.CookiesPath != "" {
		args = append(args, "--cookies", expandHomePath(cfg.CookiesPath))
	}

	args = append(args, extraArgs...)
	args = append(args,
		"-f", format,
		"-o", filepath.Join(jobDir, "%(id)s.%(ext)s"),
		"--", req.URL,
	)

	cmd := exec.CommandContext(ctx, ytdlpBin, args...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, fmt.Errorf("yt-dlp pipe: %w", err)
	}
	cmd.Stderr = cmd.Stdout

	if err := cmd.Start(); err != nil {
		return Result{}, fmt.Errorf("yt-dlp start: %w", err)
	}

	var tail strings.Builder
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 16*1024), 256*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if pct, ok := parseProgressLine(line); ok {
			if req.OnProgress != nil {
				req.OnProgress(pct)
			}
			continue
		}

		if strings.Contains(line, "[Merger]") || strings.Contains(line, "[Fixup") {
			if req.OnProgress != nil {
				req.OnProgress(95)
			}
		}

		if tail.Len() > 2000 {
			s := tail.String()
			tail.Reset()
			tail.WriteString(s[len(s)-1000:])
		}
		tail.WriteString(line)
		tail.WriteByte('\n')
	}

	if err := cmd.Wait(); err != nil {
		return Result{}, fmt.Errorf("yt-dlp failed: %w: %s", err, trimOutput([]byte(tail.String())))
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

func parseProgressLine(line string) (int, bool) {
	const prefix = "PROGRESS:"
	idx := strings.Index(line, prefix)
	if idx < 0 {
		return 0, false
	}

	raw := strings.TrimSpace(line[idx+len(prefix):])
	raw = strings.TrimSuffix(raw, "%")
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "NA") {
		return 0, false
	}

	val, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) {
		return 0, false
	}

	pct := int(math.Round(val))
	if pct < 0 {
		pct = 0
	} else if pct > 94 {
		pct = 94
	}

	return pct, true
}

func findJobOutputs(jobDir string) (mediaPath string, infoPath string, err error) {
	entries, err := os.ReadDir(jobDir)
	if err != nil {
		return "", "", fmt.Errorf("read job output directory: %w", err)
	}

	type candidate struct {
		path string
		size int64
		rank int
	}

	var best *candidate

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
		if strings.HasSuffix(name, ".part") || strings.HasSuffix(name, ".ytdl") || strings.HasPrefix(name, "thumb.") {
			continue
		}

		info, statErr := entry.Info()
		var size int64
		if statErr == nil {
			size = info.Size()
		}

		rank := mediaRank(name)
		if best == nil || rank > best.rank || (rank == best.rank && size > best.size) {
			best = &candidate{path: fullPath, size: size, rank: rank}
		}
	}

	if best == nil {
		return "", infoPath, fmt.Errorf("yt-dlp completed without producing a media file")
	}

	return best.path, infoPath, nil
}

func mediaRank(name string) int {
	ext := strings.ToLower(filepath.Ext(name))
	isVideo := ext == ".mp4" || ext == ".mkv" || ext == ".webm" || ext == ".mov"
	isAudio := ext == ".m4a" || ext == ".mp3" || ext == ".opus" || ext == ".aac" || ext == ".wav"

	switch {
	case isVideo && !fragmentSuffixRe.MatchString(name):
		return 3
	case isVideo:
		return 2
	case !isAudio:
		return 1
	default:
		return 0
	}
}

func trimOutput(out []byte) string {
	text := strings.TrimSpace(string(out))
	if len(text) <= 500 {
		return text
	}

	return text[len(text)-500:]
}
