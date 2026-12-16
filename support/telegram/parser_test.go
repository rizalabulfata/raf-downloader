package telegram

import "testing"

func TestParseCommand(t *testing.T) {
	cases := []struct {
		input    string
		wantOK   bool
		wantName string
		wantArg  string
	}{
		{"/start", true, "start", ""},
		{"/help@si_downloader_bot", true, "help", ""},
		{"/download_x_video https://x.com/user/status/1", true, "download_x_video", "https://x.com/user/status/1"},
		{"/download-x-video https://x.com/user/status/1", true, "download_x_video", "https://x.com/user/status/1"},
		{"/x https://x.com/user/status/1", true, "download_x_video", "https://x.com/user/status/1"},
		{"/download_tiktok_video https://www.tiktok.com/@a/video/1", true, "download_tiktok_video", "https://www.tiktok.com/@a/video/1"},
		{"/tt https://vm.tiktok.com/abc", true, "download_tiktok_video", "https://vm.tiktok.com/abc"},
		{"/tts https://www.tiktok.com/@a/story/1", true, "download_tiktok_story", "https://www.tiktok.com/@a/story/1"},
		{"/download_instagram https://www.instagram.com/reel/C123/", true, "download_instagram", "https://www.instagram.com/reel/C123/"},
		{"/ig https://www.instagram.com/reel/C123/", true, "download_instagram", "https://www.instagram.com/reel/C123/"},
		{"/download_youtube https://www.youtube.com/watch?v=dQw4w9WgXcQ", true, "download_youtube", "https://www.youtube.com/watch?v=dQw4w9WgXcQ"},
		{"/yt https://youtu.be/dQw4w9WgXcQ", true, "download_youtube", "https://youtu.be/dQw4w9WgXcQ"},
		{"/download https://x.com/user/status/1", true, "download", "https://x.com/user/status/1"},
		{"/status 42", true, "status", "42"},
		{"/history", true, "history", ""},
		{"hello there", false, "", ""},
		{"/", false, "", ""},
	}

	for _, tc := range cases {
		got, ok := ParseCommand(tc.input)
		if ok != tc.wantOK {
			t.Errorf("ParseCommand(%q) ok = %v, want %v", tc.input, ok, tc.wantOK)
			continue
		}
		if got.Name != tc.wantName || got.Arg != tc.wantArg {
			t.Errorf("ParseCommand(%q) = %+v, want (%q, %q)", tc.input, got, tc.wantName, tc.wantArg)
		}
	}
}

func TestParseCommandWithMapAndValidation(t *testing.T) {
	custom := map[string]string{
		CmdDownloadInstagram: "reel",
		CmdDownloadYouTube:   "tube",
	}

	got, ok := ParseCommandWithMap("/reel https://www.instagram.com/reel/C123/", custom)
	if !ok || got.Name != CmdDownloadInstagram || got.Arg != "https://www.instagram.com/reel/C123/" {
		t.Errorf("expected custom /reel to map to %s, got %+v (ok=%v)", CmdDownloadInstagram, got, ok)
	}

	got, ok = ParseCommandWithMap("/tube https://youtu.be/dQw4w9WgXcQ", custom)
	if !ok || got.Name != CmdDownloadYouTube || got.Arg != "https://youtu.be/dQw4w9WgXcQ" {
		t.Errorf("expected custom /tube to map to %s, got %+v (ok=%v)", CmdDownloadYouTube, got, ok)
	}

	valid := []string{"ig", "ig_save", "dl_2026", "a1234567890123456789012345678901"}
	for _, name := range valid {
		if !ValidateCommandName(name) {
			t.Errorf("expected ValidateCommandName(%q) to be true", name)
		}
	}

	invalid := []string{"", "start", "help", "IG", "ig-save", "a12345678901234567890123456789012"}
	for _, name := range invalid {
		if ValidateCommandName(name) {
			t.Errorf("expected ValidateCommandName(%q) to be false", name)
		}
	}
}
