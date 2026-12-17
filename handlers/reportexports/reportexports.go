package reportexports

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/reports"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	rangeKey, days := reports.ParseRange(r.URL.Query().Get("range"))
	cutoff := date.Now(r).Add(-time.Duration(days) * 24 * time.Hour)

	list, err := model.Query[models.Download]().
		With("user", "telegram_user").
		WhereNull("deleted_at").
		Where("created_at", ">=", cutoff).
		Latest("created_at").
		OrderByDesc("id").
		Limit(5000).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"ID", "Title", "Source URL", "Platform", "Via", "Requested By", "Status", "Size Bytes", "Created At"})

	for _, item := range list {
		title := ""
		if item.Title != nil {
			title = *item.Title
		}
		size := ""
		if item.FileSizeBytes != nil {
			size = strconv.FormatInt(*item.FileSizeBytes, 10)
		}

		_ = w.Write([]string{
			strconv.FormatInt(item.ID, 10),
			title,
			item.SourceURL,
			item.PlatformSlug,
			item.RequestedVia,
			requesterText(item),
			item.Status,
			size,
			item.CreatedAt.UTC().Format(time.RFC3339),
		})
	}
	w.Flush()

	res := web.Text(buf.String())
	res.Header.Set("Content-Type", "text/csv; charset=utf-8")
	res.Header.Set("Content-Disposition", fmt.Sprintf(`attachment; filename="downloads-report-%s.csv"`, rangeKey))
	return res
}

func requesterText(item models.Download) string {
	if item.User != nil {
		return fmt.Sprintf("%s (%s)", item.User.Name, item.User.Email)
	}
	if item.TelegramUser != nil {
		name := strings.TrimSpace(item.TelegramUser.FirstName)
		if item.TelegramUser.LastName != nil && *item.TelegramUser.LastName != "" {
			name = strings.TrimSpace(name + " " + *item.TelegramUser.LastName)
		}
		if item.TelegramUser.Username != nil && *item.TelegramUser.Username != "" {
			return fmt.Sprintf("%s (@%s)", name, *item.TelegramUser.Username)
		}
		return fmt.Sprintf("%s (tg:%d)", name, item.TelegramUser.TelegramID)
	}
	return ""
}
