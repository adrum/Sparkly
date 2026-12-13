package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUserTypeToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("user_type").Default("user")
	})
}
