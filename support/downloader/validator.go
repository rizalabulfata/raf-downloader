package downloader

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

var (
	ErrInvalidURL          = errors.New("invalid or disallowed download URL")
	ErrUnsupportedPlatform = errors.New("no enabled extractor matches this URL")
)

var allowedTikTokHosts = map[string]bool{
	"tiktok.com":     true,
	"www.tiktok.com": true,
	"m.tiktok.com":   true,
	"vm.tiktok.com":  true,
	"vt.tiktok.com":  true,
}

var allowedXHosts = map[string]bool{
	"x.com":              true,
	"www.x.com":          true,
	"mobile.x.com":       true,
	"twitter.com":        true,
	"www.twitter.com":    true,
	"mobile.twitter.com": true,
}

var allowedInstagramHosts = map[string]bool{
	"instagram.com":     true,
	"www.instagram.com": true,
	"m.instagram.com":   true,
}

var allowedYouTubeHosts = map[string]bool{
	"youtube.com":     true,
	"www.youtube.com": true,
	"m.youtube.com":   true,
	"youtu.be":        true,
}

func ValidateURL(rawURL string) (*url.URL, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" || len(trimmed) > 2048 {
		return nil, ErrInvalidURL
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] < 0x20 || trimmed[i] == 0x7f {
			return nil, ErrInvalidURL
		}
	}

	u, err := url.Parse(trimmed)
	if err != nil {
		return nil, ErrInvalidURL
	}

	if !strings.EqualFold(u.Scheme, "https") || u.User != nil {
		return nil, ErrInvalidURL
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" || net.ParseIP(host) != nil {
		return nil, ErrInvalidURL
	}

	if host == "localhost" || strings.HasSuffix(host, ".local") || strings.HasSuffix(host, ".internal") {
		return nil, ErrInvalidURL
	}

	if !allowedTikTokHosts[host] && !allowedXHosts[host] && !allowedInstagramHosts[host] && !allowedYouTubeHosts[host] {
		return nil, ErrInvalidURL
	}

	return u, nil
}

func MatchesTikTokVideo(rawURL string) bool {
	u, err := ValidateURL(rawURL)
	if err != nil {
		return false
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !allowedTikTokHosts[host] {
		return false
	}

	path := strings.Trim(u.Path, "/")
	if host == "vm.tiktok.com" || host == "vt.tiktok.com" {
		return path != ""
	}

	if strings.Contains(u.Path, "/story/") {
		return false
	}

	return strings.Contains(u.Path, "/video/")
}

func MatchesXVideo(rawURL string) bool {
	u, err := ValidateURL(rawURL)
	if err != nil {
		return false
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !allowedXHosts[host] {
		return false
	}

	return strings.Contains(u.Path, "/status/")
}

func MatchesTikTokStory(rawURL string) bool {
	u, err := ValidateURL(rawURL)
	if err != nil {
		return false
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !allowedTikTokHosts[host] {
		return false
	}

	return strings.Contains(u.Path, "/story/")
}

func MatchesInstagram(rawURL string) bool {
	u, err := ValidateURL(rawURL)
	if err != nil {
		return false
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !allowedInstagramHosts[host] {
		return false
	}

	for _, prefix := range []string{"/reel/", "/reels/", "/p/", "/tv/", "/stories/"} {
		if strings.Contains(u.Path, prefix) {
			return true
		}
	}

	return false
}

func MatchesYouTube(rawURL string) bool {
	u, err := ValidateURL(rawURL)
	if err != nil {
		return false
	}

	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !allowedYouTubeHosts[host] {
		return false
	}

	if host == "youtu.be" {
		return strings.Trim(u.Path, "/") != ""
	}

	if u.Path == "/watch" && strings.TrimSpace(u.Query().Get("v")) != "" {
		return true
	}

	return strings.HasPrefix(u.Path, "/shorts/") && len(strings.Trim(u.Path, "/")) > len("shorts/")
}
