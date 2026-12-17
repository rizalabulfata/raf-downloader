package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addProgressToDownloadsTable(ctx context.Context) error {
	return schema.Alter(ctx, "downloads", func(table *schema.Blueprint) {
		table.Integer("progress").Default(0)
	})
}
