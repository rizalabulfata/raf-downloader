package downloader

import (
	"strings"
	"testing"
)

func TestBuildDownloadFilename(t *testing.T) {
	title := `  Cool / Video: "Test"? <2026>  `
	got := BuildDownloadFilename(42, &title, ".mp4", "title", 100)
	if got != "Cool Video Test 2026.mp4" {
		t.Errorf("unexpected sanitized filename: %q", got)
	}

	longTitle := strings.Repeat("a", 150)
	gotLong := BuildDownloadFilename(42, &longTitle, ".mp4", "title", 100)
	if len([]rune(gotLong)) > 100 {
		t.Errorf("expected filename <= 100 runes, got %d (%q)", len([]rune(gotLong)), gotLong)
	}
	if !strings.HasSuffix(gotLong, ".mp4") {
		t.Errorf("expected .mp4 suffix, got %q", gotLong)
	}

	gotID := BuildDownloadFilename(42, &title, ".mp4", "id", 100)
	if gotID != "download-42.mp4" {
		t.Errorf("expected id fallback, got %q", gotID)
	}

	empty := "   ///   "
	gotEmpty := BuildDownloadFilename(42, &empty, "", "title", 100)
	if gotEmpty != "download-42.mp4" {
		t.Errorf("expected empty sanitized title fallback, got %q", gotEmpty)
	}
}
