package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDownloadsTable(ctx context.Context) error {
	return schema.Create(ctx, "downloads", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("telegram_user_id").Nullable().Constrained().NullOnDelete()
		table.String("platform_slug").Index()
		table.Text("source_url")
		table.Text("canonical_url").Nullable()
		table.String("title").Nullable()
		table.String("author_handle").Nullable()
		table.Text("thumbnail_url").Nullable()
		table.String("status").Default("queued")
		table.String("requested_via").Default("web")
		table.String("quality").Default("best")
		table.Text("file_path").Nullable()
		table.BigInteger("file_size_bytes").Nullable()
		table.String("mime_type").Nullable()
		table.Integer("duration_seconds").Nullable()
		table.BigInteger("telegram_chat_id").Nullable()
		table.BigInteger("telegram_message_id").Nullable()
		table.Timestamp("delivered_at").Nullable()
		table.Text("delivery_error").Nullable()
		table.JSONB("metadata").Default("{}")
		table.Text("error_message").Nullable()
		table.Timestamp("started_at").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamp("expires_at").Nullable()
		table.SoftDeletes()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("platform_slug", "created_at")
		table.Index("telegram_user_id", "created_at")
	})
}
