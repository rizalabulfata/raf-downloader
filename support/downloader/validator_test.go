package downloader

import "testing"

func TestValidateURL(t *testing.T) {
	valid := []string{
		"https://x.com/biduanssavers/status/2133030639243039067/video/1",
		"https://twitter.com/user/status/1234567890",
		"https://www.tiktok.com/@artum8.9/video/7718617083684195592?is_from_webapp=1",
		"https://vm.tiktok.com/ZM123456/",
		"https://vt.tiktok.com/ZS123456/",
		"https://www.tiktok.com/@artum8.9/story/7718617083684195592",
		"https://www.instagram.com/reel/C1234567890/",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://youtube.com/shorts/abc123DEF",
		"https://youtu.be/dQw4w9WgXcQ",
	}

	for _, raw := range valid {
		if _, err := ValidateURL(raw); err != nil {
			t.Errorf("expected %q to be valid, got %v", raw, err)
		}
	}

	invalid := []string{
		"",
		"http://x.com/user/status/123",
		"file:///etc/passwd",
		"https://127.0.0.1/video/1",
		"https://169.254.169.254/latest/meta-data",
		"https://localhost/video/1",
		"https://user:pass@x.com/user/status/123",
		"https://evil.com/video/1",
		"https://x.com.evil.com/user/status/123",
	}

	for _, raw := range invalid {
		if _, err := ValidateURL(raw); err == nil {
			t.Errorf("expected %q to be rejected", raw)
		}
	}
}

func TestPlatformMatchers(t *testing.T) {
	if !MatchesTikTokVideo("https://www.tiktok.com/@artum8.9/video/7718617083684195592") {
		t.Error("expected TikTok video URL to match")
	}
	if !MatchesTikTokVideo("https://vm.tiktok.com/ZM123456/") {
		t.Error("expected vm.tiktok.com URL to match")
	}
	if MatchesTikTokVideo("https://www.tiktok.com/@user/story/12345") {
		t.Error("expected TikTok story URL not to match TikTokVideo")
	}
	if MatchesTikTokVideo("https://x.com/user/status/12345") {
		t.Error("expected X URL not to match TikTokVideo")
	}

	if !MatchesXVideo("https://x.com/biduanssavers/status/2133030639243039067/video/1") {
		t.Error("expected X status URL to match")
	}
	if !MatchesXVideo("https://twitter.com/user/status/12345") {
		t.Error("expected twitter.com status URL to match")
	}
	if MatchesXVideo("https://x.com/home") {
		t.Error("expected non-status X URL not to match")
	}

	if !MatchesTikTokStory("https://www.tiktok.com/@user/story/12345") {
		t.Error("expected TikTok story URL to match")
	}
	if MatchesTikTokStory("https://www.tiktok.com/@user/video/12345") {
		t.Error("expected TikTok video URL not to match TikTokStory")
	}

	if !MatchesInstagram("https://www.instagram.com/reel/C123456/") {
		t.Error("expected Instagram reel URL to match")
	}
	if !MatchesInstagram("https://instagram.com/p/C123456/") {
		t.Error("expected Instagram post URL to match")
	}
	if MatchesInstagram("https://www.instagram.com/explore/") {
		t.Error("expected Instagram explore URL not to match")
	}

	if !MatchesYouTube("https://www.youtube.com/watch?v=dQw4w9WgXcQ") {
		t.Error("expected YouTube watch URL to match")
	}
	if !MatchesYouTube("https://youtube.com/shorts/abc123DEF") {
		t.Error("expected YouTube shorts URL to match")
	}
	if !MatchesYouTube("https://youtu.be/dQw4w9WgXcQ") {
		t.Error("expected youtu.be URL to match")
	}
	if MatchesYouTube("https://www.youtube.com/watch") {
		t.Error("expected YouTube watch URL without v param not to match")
	}
}
