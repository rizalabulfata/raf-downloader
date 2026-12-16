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
