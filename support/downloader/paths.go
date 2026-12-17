package downloader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func VerifyStoredFile(storageDir, filePath string) (string, error) {
	if storageDir == "" {
		storageDir = "storage/app/downloads"
	}

	absStorage, err := filepath.Abs(storageDir)
	if err != nil {
		return "", fmt.Errorf("resolve storage dir: %w", err)
	}

	absFile, err := filepath.Abs(filePath)
	if err != nil {
		return "", fmt.Errorf("resolve file path: %w", err)
	}

	rel, err := filepath.Rel(absStorage, absFile)
	if err != nil {
		return "", fmt.Errorf("compare file path: %w", err)
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || rel == "." {
		return "", fmt.Errorf("file path escapes storage directory")
	}

	info, err := os.Lstat(absFile)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("stored path is not a regular file")
	}

	return absFile, nil
}

func BuildDownloadFilename(downloadID int64, title *string, ext string, strategy string, maxLen int) string {
	ext = strings.TrimSpace(ext)
	if ext == "" {
		ext = ".mp4"
	} else if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}

	if maxLen < 20 {
		maxLen = 100
	}

	if strategy == "id" || title == nil {
		return fmt.Sprintf("download-%d%s", downloadID, ext)
	}

	cleaned := sanitizeFilename(*title)
	if cleaned == "" {
		return fmt.Sprintf("download-%d%s", downloadID, ext)
	}

	extRunes := len([]rune(ext))
	maxBaseRunes := maxLen - extRunes
	if maxBaseRunes < 8 {
		maxBaseRunes = 8
	}

	runes := []rune(cleaned)
	if len(runes) > maxBaseRunes {
		cleaned = strings.TrimRight(string(runes[:maxBaseRunes]), " .-")
	}

	if cleaned == "" {
		return fmt.Sprintf("download-%d%s", downloadID, ext)
	}

	return cleaned + ext
}

func sanitizeFilename(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))

	for _, r := range raw {
		if unicode.IsControl(r) {
			b.WriteByte(' ')
			continue
		}
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			b.WriteByte(' ')
		default:
			b.WriteRune(r)
		}
	}

	collapsed := strings.Join(strings.Fields(b.String()), " ")
	return strings.Trim(collapsed, " .")
}
