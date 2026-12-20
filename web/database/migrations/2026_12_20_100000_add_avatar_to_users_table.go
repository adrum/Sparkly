package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAvatarToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Text("avatar").Nullable()
	})
}
