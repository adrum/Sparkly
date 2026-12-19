package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addOIDCIdentityToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("oidc_provider").Nullable()
		table.String("oidc_subject").Nullable()

		table.Unique("oidc_provider", "oidc_subject")
	})
}
