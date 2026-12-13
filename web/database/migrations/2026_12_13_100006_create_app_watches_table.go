package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAppWatchesTable(ctx context.Context) error {
	return schema.Create(ctx, "app_watches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("app_id").Constrained().CascadeOnDelete()
		table.String("feed_kind").Nullable()
		table.Timestamps()

		table.Unique("user_id", "app_id", "feed_kind")
	})
}
