package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTelegramUpdatesTable(ctx context.Context) error {
	return schema.Create(ctx, "telegram_updates", func(table *schema.Blueprint) {
		table.BigInteger("update_id").Primary()
		table.Timestamp("created_at").UseCurrent()
	})
}
