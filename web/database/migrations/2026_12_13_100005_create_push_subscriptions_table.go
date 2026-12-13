package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPushSubscriptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "push_subscriptions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("device_id").Nullable().Constrained().NullOnDelete()
		table.Text("endpoint")
		table.String("endpoint_hash").Length(64).Unique()
		table.String("public_key")
		table.String("auth_token")
		table.String("content_encoding").Default("aes128gcm")
		table.Timestamp("last_used_at").Nullable()
		table.Timestamps()
	})
}
