package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAppSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "app_settings", func(table *schema.Blueprint) {
		table.String("key").Primary()
		table.JSONB("value")
		table.Timestamp("updated_at").UseCurrent()
	})
}
