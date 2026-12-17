package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

var ErrNotConfigured = errors.New("telegram bot token is not configured")

type Client interface {
	Configured() bool
	SendMessage(ctx context.Context, chatID int64, text string) (int64, error)
	EditMessageText(ctx context.Context, chatID, messageID int64, text string) error
	DeleteMessage(ctx context.Context, chatID, messageID int64) error
	SendVideo(ctx context.Context, chatID int64, filePath, caption string) error
	SetWebhook(ctx context.Context, webhookURL, secretToken string) error
	GetWebhookInfo(ctx context.Context) (WebhookInfo, error)
	SetMyCommands(ctx context.Context, commands []BotCommand) error
	GetUpdates(ctx context.Context, offset int64, timeoutSeconds int) ([]Update, error)
}

type HTTPClient struct {
	token           string
	baseURL         string
	httpClient      *http.Client
	webhookMu       sync.Mutex
	cachedWebhook   WebhookInfo
	webhookCachedAt time.Time
}

func NewHTTPClient(token string) *HTTPClient {
	return &HTTPClient{
		token:   token,
		baseURL: "https://api.telegram.org",
		httpClient: &http.Client{
			Timeout: 75 * time.Second,
		},
	}
}

func (c *HTTPClient) Configured() bool {
	return c != nil && c.token != ""
}

func (c *HTTPClient) SendMessage(ctx context.Context, chatID int64, text string) (int64, error) {
	var msg Message
	err := c.postJSON(ctx, "sendMessage", map[string]any{
		"chat_id":                  chatID,
		"text":                     text,
		"disable_web_page_preview": true,
	}, &msg)
	if err != nil {
		return 0, err
	}

	return msg.MessageID, nil
}

func (c *HTTPClient) EditMessageText(ctx context.Context, chatID, messageID int64, text string) error {
	return c.postJSON(ctx, "editMessageText", map[string]any{
		"chat_id":                  chatID,
		"message_id":               messageID,
		"text":                     text,
		"disable_web_page_preview": true,
	}, nil)
}

func (c *HTTPClient) DeleteMessage(ctx context.Context, chatID, messageID int64) error {
	return c.postJSON(ctx, "deleteMessage", map[string]any{
		"chat_id":    chatID,
		"message_id": messageID,
	}, nil)
}

func (c *HTTPClient) SendVideo(ctx context.Context, chatID int64, filePath, caption string) error {
	if !c.Configured() {
		return ErrNotConfigured
	}

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("open video file: %w", err)
	}
	defer file.Close()

	pr, pw := io.Pipe()
	writer := multipart.NewWriter(pw)

	go func() {
		defer pw.Close()
		defer writer.Close()

		_ = writer.WriteField("chat_id", strconv.FormatInt(chatID, 10))
		_ = writer.WriteField("supports_streaming", "true")
		if caption != "" {
			_ = writer.WriteField("caption", caption)
		}

		part, err := writer.CreateFormFile("video", filepath.Base(filePath))
		if err != nil {
			_ = pw.CloseWithError(err)
			return
		}
		if _, err := io.Copy(part, file); err != nil {
			_ = pw.CloseWithError(err)
			return
		}
	}()

	endpoint := fmt.Sprintf("%s/bot%s/sendVideo", c.baseURL, c.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, pr)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return decodeAPIResponse(resp.Body, nil)
}

func (c *HTTPClient) SetWebhook(ctx context.Context, webhookURL, secretToken string) error {
	payload := map[string]any{
		"url":             webhookURL,
		"allowed_updates": []string{"message"},
	}
	if secretToken != "" {
		payload["secret_token"] = secretToken
	}

	err := c.postJSON(ctx, "setWebhook", payload, nil)
	if err == nil {
		c.webhookMu.Lock()
		c.webhookCachedAt = time.Time{}
		c.webhookMu.Unlock()
	}

	return err
}

func (c *HTTPClient) GetWebhookInfo(ctx context.Context) (WebhookInfo, error) {
	c.webhookMu.Lock()
	if !c.webhookCachedAt.IsZero() && time.Since(c.webhookCachedAt) < 30*time.Second {
		cached := c.cachedWebhook
		c.webhookMu.Unlock()
		return cached, nil
	}
	c.webhookMu.Unlock()

	var info WebhookInfo
	err := c.postJSON(ctx, "getWebhookInfo", map[string]any{}, &info)
	if err == nil {
		c.webhookMu.Lock()
		c.cachedWebhook = info
		c.webhookCachedAt = time.Now()
		c.webhookMu.Unlock()
	}

	return info, err
}

func (c *HTTPClient) SetMyCommands(ctx context.Context, commands []BotCommand) error {
	return c.postJSON(ctx, "setMyCommands", map[string]any{
		"commands": commands,
	}, nil)
}

func (c *HTTPClient) GetUpdates(ctx context.Context, offset int64, timeoutSeconds int) ([]Update, error) {
	var updates []Update
	err := c.postJSON(ctx, "getUpdates", map[string]any{
		"offset":          offset,
		"timeout":         timeoutSeconds,
		"allowed_updates": []string{"message"},
	}, &updates)

	return updates, err
}

func (c *HTTPClient) postJSON(ctx context.Context, method string, payload any, dest any) error {
	if !c.Configured() {
		return ErrNotConfigured
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/bot%s/%s", c.baseURL, c.token, method)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return decodeAPIResponse(resp.Body, dest)
}

func decodeAPIResponse(r io.Reader, dest any) error {
	var envelope struct {
		OK          bool            `json:"ok"`
		Result      json.RawMessage `json:"result"`
		Description string          `json:"description"`
		ErrorCode   int             `json:"error_code"`
	}
	if err := json.NewDecoder(r).Decode(&envelope); err != nil {
		return fmt.Errorf("decode telegram response: %w", err)
	}

	if !envelope.OK {
		return fmt.Errorf("telegram API error %d: %s", envelope.ErrorCode, envelope.Description)
	}

	if dest != nil && len(envelope.Result) > 0 {
		if err := json.Unmarshal(envelope.Result, dest); err != nil {
			return fmt.Errorf("decode telegram result: %w", err)
		}
	}

	return nil
}
