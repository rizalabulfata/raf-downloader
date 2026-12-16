package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTelegramUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "telegram_users", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("telegram_id").Unique()
		table.String("username").Nullable()
		table.String("first_name")
		table.String("last_name").Nullable()
		table.Boolean("is_allowed").Default(false)
		table.Integer("daily_quota").Default(20)
		table.Timestamp("last_active_at").Nullable()
		table.Timestamps()
	})
}
