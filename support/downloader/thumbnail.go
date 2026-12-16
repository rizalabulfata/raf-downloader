package downloader

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const maxThumbnailBytes = 2 * 1024 * 1024

func DownloadThumbnail(ctx context.Context, storageDir string, downloadID int64, rawThumbURL string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawThumbURL))
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.Hostname() == "" || u.User != nil {
		return "", fmt.Errorf("invalid thumbnail URL")
	}

	if storageDir == "" {
		storageDir = "storage/app/downloads"
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			DialContext: safeDialContext,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("too many redirects")
			}
			if !strings.EqualFold(req.URL.Scheme, "https") || req.URL.User != nil {
				return fmt.Errorf("disallowed redirect scheme")
			}
			return nil
		},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", err
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("thumbnail HTTP %d", resp.StatusCode)
	}

	ct := strings.ToLower(strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0]))
	ext := extForImageMIME(ct)
	if ext == "" {
		return "", fmt.Errorf("unsupported thumbnail content type %q", ct)
	}

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxThumbnailBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) == 0 || len(data) > maxThumbnailBytes {
		return "", fmt.Errorf("thumbnail size out of bounds")
	}

	jobDir := filepath.Join(storageDir, strconv.FormatInt(downloadID, 10))
	if err := os.MkdirAll(jobDir, 0o755); err != nil {
		return "", err
	}

	target := filepath.Join(jobDir, "thumb"+ext)
	if err := os.WriteFile(target, data, 0o644); err != nil {
		return "", err
	}

	return target, nil
}

func safeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil || len(ips) == 0 {
		return nil, fmt.Errorf("resolve thumbnail host: %w", err)
	}

	for _, ip := range ips {
		if isDisallowedIP(ip.IP) {
			return nil, fmt.Errorf("disallowed thumbnail IP %s", ip.IP)
		}
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	return dialer.DialContext(ctx, network, net.JoinHostPort(ips[0].IP.String(), port))
}

func isDisallowedIP(ip net.IP) bool {
	return ip == nil ||
		ip.IsLoopback() ||
		ip.IsPrivate() ||
		ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsMulticast() ||
		ip.IsUnspecified()
}

func extForImageMIME(ct string) string {
	switch ct {
	case "image/jpeg", "image/jpg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/webp":
		return ".webp"
	case "image/gif":
		return ".gif"
	default:
		return ""
	}
}
