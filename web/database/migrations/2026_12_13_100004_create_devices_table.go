package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createDevicesTable(ctx context.Context) error {
	return schema.Create(ctx, "devices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("platform")
		table.String("udid").Nullable()
		table.String("model").Nullable()
		table.String("os_version").Nullable()
		table.Timestamp("enrolled_at").Nullable()
		table.String("apple_device_id").Nullable()
		table.Timestamp("apple_registered_at").Nullable()
		table.Text("apple_registration_error").Nullable()
		table.String("token").Length(64).Unique()
		table.Timestamp("last_seen_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "platform")
	})
}
