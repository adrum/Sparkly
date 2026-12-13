package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAppsTable(ctx context.Context) error {
	return schema.Create(ctx, "apps", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.String("bundle_id").Nullable()
		table.Text("description").Nullable()
		table.String("icon_path").Nullable()
		table.Boolean("is_hidden").Default(false).Index()
		table.JSONB("overrides").Nullable()
		table.Timestamp("last_synced_at").Nullable()
		table.Text("sync_error").Nullable()
		table.Timestamps()
	})
}
