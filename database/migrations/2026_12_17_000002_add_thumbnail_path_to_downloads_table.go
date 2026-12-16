package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addThumbnailPathToDownloadsTable(ctx context.Context) error {
	return schema.Alter(ctx, "downloads", func(table *schema.Blueprint) {
		table.Text("thumbnail_path").Nullable()
	})
}
