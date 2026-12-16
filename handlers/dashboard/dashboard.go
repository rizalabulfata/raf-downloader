package dashboard

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Metrics struct {
	Downloads24h int64 `json:"downloads_24h"`
	ActiveQueue  int64 `json:"active_queue"`
	SuccessRate  int   `json:"success_rate"`
	StorageBytes int64 `json:"storage_bytes"`
}

func Index(r *web.Request) *web.Response {
	since := date.Now(r).Add(-24 * time.Hour)

	downloads24h, err := db.Table("downloads").
		WhereNull("deleted_at").
		Where("created_at", ">=", since).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	activeQueue, err := db.Table("downloads").
		WhereNull("deleted_at").
		WhereIn("status", []string{models.StatusQueued, models.StatusProcessing}).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	completed24h, err := db.Table("downloads").
		WhereNull("deleted_at").
		Where("created_at", ">=", since).
		WhereEq("status", models.StatusCompleted).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	failed24h, err := db.Table("downloads").
		WhereNull("deleted_at").
		Where("created_at", ">=", since).
		WhereEq("status", models.StatusFailed).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	successRate := 100
	if finished := completed24h + failed24h; finished > 0 {
		successRate = int((completed24h * 100) / finished)
	}

	storageSum, err := db.Table("downloads").
		WhereNull("deleted_at").
		WhereNotNull("file_path").
		WhereNotNull("file_size_bytes").
		Sum[*int64](r, "file_size_bytes")
	if err != nil {
		return web.Fail(err)
	}

	var storageBytes int64
	if storageSum != nil {
		storageBytes = *storageSum
	}

	platforms, err := model.Query[models.Platform]().
		WhereEq("enabled", true).
		OrderBy("name").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	recentDownloads, err := model.Query[models.Download]().
		WhereNull("deleted_at").
		Latest("created_at").
		OrderByDesc("id").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"metrics": Metrics{
			Downloads24h: int64(downloads24h),
			ActiveQueue:  int64(activeQueue),
			SuccessRate:  successRate,
			StorageBytes: storageBytes,
		},
		"platforms":       platforms,
		"recentDownloads": recentDownloads,
	})
}
