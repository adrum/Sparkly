package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInstallEventsTable(ctx context.Context) error {
	return schema.Create(ctx, "install_events", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("build_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("app_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("device_id").Nullable().Constrained().NullOnDelete()
		table.String("app_slug").Nullable()
		table.String("build_version").Nullable()
		table.String("status")
		table.String("source").Default("pwa")
		table.String("ip_address").Length(45).Nullable()
		table.Text("user_agent").Nullable()
		table.Text("error").Nullable()
		table.Timestamps()

		table.Index("app_id", "created_at")
		table.Index("user_id", "created_at")
	})
}
