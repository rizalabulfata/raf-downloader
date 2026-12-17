package memberdownloadstatuses

import (
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	ids := parseIDs(r.URL.Query().Get("ids"), 50)
	if len(ids) == 0 {
		return web.JSON([]models.Download{})
	}

	user := models.CurrentUser(r)
	query := model.Query[models.Download]().
		WhereNull("deleted_at").
		WhereIn("id", ids)
	if user.IsAdmin {
		query = query.With("user", "telegram_user")
	} else {
		query = query.WhereEq("user_id", user.ID)
	}

	downloads, err := query.Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(downloads)
}

func parseIDs(raw string, limit int) []int64 {
	parts := strings.Split(raw, ",")
	seen := make(map[int64]struct{}, len(parts))
	ids := make([]int64, 0, min(len(parts), limit))

	for _, part := range parts {
		id, err := strconv.ParseInt(strings.TrimSpace(part), 10, 64)
		if err != nil || id <= 0 {
			continue
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
		if len(ids) >= limit {
			break
		}
	}

	return ids
}
