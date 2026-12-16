package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMemberFieldsToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Integer("daily_quota").Default(20)
		table.Boolean("is_active").Default(true)
	})
}
