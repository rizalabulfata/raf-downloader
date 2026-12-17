package downloader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseProgressLine(t *testing.T) {
	cases := []struct {
		line    string
		wantPct int
		wantOK  bool
	}{
		{"PROGRESS:  42.3%", 42, true},
		{"PROGRESS:100.0%", 94, true},
		{"PROGRESS: 0.0%", 0, true},
		{"PROGRESS:  NA", 0, false},
		{"[download] Destination: clip.mp4", 0, false},
	}

	for _, tc := range cases {
		got, ok := parseProgressLine(tc.line)
		if ok != tc.wantOK || got != tc.wantPct {
			t.Errorf("parseProgressLine(%q) = (%d, %v), want (%d, %v)", tc.line, got, ok, tc.wantPct, tc.wantOK)
		}
	}
}

func TestFindJobOutputsPrefersMergedVideoOverAudioAndThumb(t *testing.T) {
	dir := t.TempDir()

	files := map[string]string{
		"clip.info.json": `{"title":"demo"}`,
		"thumb.jpg":      "jpeg",
		"clip.m4a":       "audio-stream-data-longer",
		"clip.f137.mp4":  "video-frag",
		"clip.mp4":       "merged-mp4",
	}

	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mediaPath, infoPath, err := findJobOutputs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(mediaPath) != "clip.mp4" {
		t.Errorf("expected clip.mp4, got %s", filepath.Base(mediaPath))
	}
	if filepath.Base(infoPath) != "clip.info.json" {
		t.Errorf("expected clip.info.json, got %s", filepath.Base(infoPath))
	}
}

func TestExpandHomePath(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		t.Skip("no home dir available")
	}

	got := expandHomePath("~/.local/bin/ffmpeg")
	want := filepath.Join(home, ".local/bin/ffmpeg")
	if got != want {
		t.Errorf("expandHomePath = %q, want %q", got, want)
	}

	if abs := expandHomePath("/usr/bin/ffmpeg"); abs != "/usr/bin/ffmpeg" {
		t.Errorf("expected absolute path unchanged, got %q", abs)
	}
}
