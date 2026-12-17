package reports

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type Summary struct {
	Total       int64 `json:"total"`
	Completed   int64 `json:"completed"`
	Failed      int64 `json:"failed"`
	SuccessRate int   `json:"success_rate"`
	TotalBytes  int64 `json:"total_bytes"`
	UniqueUsers int64 `json:"unique_users"`
}

type DailyPoint struct {
	Day       string `json:"day" db:"day"`
	Total     int64  `json:"total" db:"total"`
	Completed int64  `json:"completed" db:"completed"`
	Failed    int64  `json:"failed" db:"failed"`
}

type PlatformRow struct {
	PlatformSlug string `json:"platform_slug" db:"platform_slug"`
	Total        int64  `json:"total" db:"total"`
	Completed    int64  `json:"completed" db:"completed"`
	Failed       int64  `json:"failed" db:"failed"`
	TotalBytes   int64  `json:"total_bytes" db:"total_bytes"`
}

type SourceRow struct {
	RequestedVia string `json:"requested_via" db:"requested_via"`
	Total        int64  `json:"total" db:"total"`
}

type TopUserRow struct {
	Name       string `json:"name" db:"name"`
	Identifier string `json:"identifier" db:"identifier"`
	Channel    string `json:"channel" db:"channel"`
	Total      int64  `json:"total" db:"total"`
	Completed  int64  `json:"completed" db:"completed"`
	TotalBytes int64  `json:"total_bytes" db:"total_bytes"`
}

func ParseRange(raw string) (string, int) {
	switch raw {
	case "7d":
		return "7d", 7
	case "90d":
		return "90d", 90
	default:
		return "30d", 30
	}
}

func Index(r *web.Request) *web.Response {
	rangeKey, days := ParseRange(r.URL.Query().Get("range"))
	cutoff := date.Now(r).Add(-time.Duration(days) * 24 * time.Hour)

	type summaryRow struct {
		Total       int64 `db:"total"`
		Completed   int64 `db:"completed"`
		Failed      int64 `db:"failed"`
		TotalBytes  int64 `db:"total_bytes"`
		UniqueUsers int64 `db:"unique_users"`
	}

	sumRow, err := db.SelectOne[summaryRow](r, `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			COUNT(*) FILTER (WHERE status = 'failed') AS failed,
			COALESCE(SUM(file_size_bytes) FILTER (WHERE status = 'completed'), 0) AS total_bytes,
			COUNT(DISTINCT COALESCE('u:' || user_id::text, 't:' || telegram_user_id::text)) AS unique_users
		FROM downloads
		WHERE deleted_at IS NULL AND created_at >= ?
	`, cutoff)
	if err != nil {
		return web.Fail(err)
	}

	successRate := 100
	if finished := sumRow.Completed + sumRow.Failed; finished > 0 {
		successRate = int((sumRow.Completed * 100) / finished)
	}

	daily, err := db.Select[DailyPoint](r, `
		SELECT
			TO_CHAR(DATE(created_at), 'YYYY-MM-DD') AS day,
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			COUNT(*) FILTER (WHERE status = 'failed') AS failed
		FROM downloads
		WHERE deleted_at IS NULL AND created_at >= ?
		GROUP BY DATE(created_at)
		ORDER BY DATE(created_at) ASC
	`, cutoff)
	if err != nil {
		return web.Fail(err)
	}

	platforms, err := db.Select[PlatformRow](r, `
		SELECT
			platform_slug,
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE status = 'completed') AS completed,
			COUNT(*) FILTER (WHERE status = 'failed') AS failed,
			COALESCE(SUM(file_size_bytes) FILTER (WHERE status = 'completed'), 0) AS total_bytes
		FROM downloads
		WHERE deleted_at IS NULL AND created_at >= ?
		GROUP BY platform_slug
		ORDER BY total DESC, platform_slug ASC
	`, cutoff)
	if err != nil {
		return web.Fail(err)
	}

	sources, err := db.Select[SourceRow](r, `
		SELECT requested_via, COUNT(*) AS total
		FROM downloads
		WHERE deleted_at IS NULL AND created_at >= ?
		GROUP BY requested_via
		ORDER BY total DESC
	`, cutoff)
	if err != nil {
		return web.Fail(err)
	}

	topUsers, err := db.Select[TopUserRow](r, `
		SELECT name, identifier, channel, total, completed, total_bytes
		FROM (
			SELECT
				u.name AS name,
				u.email AS identifier,
				'web' AS channel,
				COUNT(*) AS total,
				COUNT(*) FILTER (WHERE d.status = 'completed') AS completed,
				COALESCE(SUM(d.file_size_bytes) FILTER (WHERE d.status = 'completed'), 0) AS total_bytes
			FROM downloads d
			JOIN users u ON u.id = d.user_id
			WHERE d.deleted_at IS NULL AND d.created_at >= ?
			GROUP BY u.id, u.name, u.email

			UNION ALL

			SELECT
				TRIM(COALESCE(tu.first_name, '') || ' ' || COALESCE(tu.last_name, '')) AS name,
				COALESCE('@' || NULLIF(tu.username, ''), tu.telegram_id::text) AS identifier,
				'telegram' AS channel,
				COUNT(*) AS total,
				COUNT(*) FILTER (WHERE d.status = 'completed') AS completed,
				COALESCE(SUM(d.file_size_bytes) FILTER (WHERE d.status = 'completed'), 0) AS total_bytes
			FROM downloads d
			JOIN telegram_users tu ON tu.id = d.telegram_user_id
			WHERE d.deleted_at IS NULL AND d.created_at >= ? AND d.user_id IS NULL
			GROUP BY tu.id, tu.first_name, tu.last_name, tu.username, tu.telegram_id
		) combined
		ORDER BY total DESC, completed DESC
		LIMIT 10
	`, cutoff, cutoff)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Reports/Index", inertia.Props{
		"range": rangeKey,
		"summary": Summary{
			Total:       sumRow.Total,
			Completed:   sumRow.Completed,
			Failed:      sumRow.Failed,
			SuccessRate: successRate,
			TotalBytes:  sumRow.TotalBytes,
			UniqueUsers: sumRow.UniqueUsers,
		},
		"daily":     daily,
		"platforms": platforms,
		"sources":   sources,
		"topUsers":  topUsers,
	})
}
