package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlatformsTable(ctx context.Context) error {
	return schema.Create(ctx, "platforms", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.Boolean("enabled").Default(false)
		table.String("extractor_driver").Default("ytdlp")
		table.String("max_quality").Default("best")
		table.Integer("rate_limit_per_minute").Default(30)
		table.JSONB("config").Default("{}")
		table.Timestamps()
	})
}
