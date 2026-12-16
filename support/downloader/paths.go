package downloader

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
