package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAppFeedsTable(ctx context.Context) error {
	return schema.Create(ctx, "app_feeds", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("app_id").Constrained().CascadeOnDelete()
		table.String("kind")
		table.String("platform")
		table.String("variant")
		table.String("title").Nullable()
		table.String("checksum").Length(64).Nullable()
		table.Integer("build_count").Default(0)
		table.Timestamp("last_synced_at").Nullable()
		table.Text("sync_error").Nullable()
		table.JSONB("item_errors").Nullable()
		table.Timestamps()

		table.Unique("app_id", "kind")
	})
}
