package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// indexForeignKeys covers the foreign keys no earlier index starts with, so
// deleting a parent row or joining from it doesn't scan the child table.
func indexForeignKeys(ctx context.Context) error {
	for table, columns := range map[string][]string{
		"app_watches":        {"app_id"},
		"install_events":     {"build_id", "device_id"},
		"push_subscriptions": {"device_id", "user_id"},
	} {
		err := schema.Alter(ctx, table, func(table *schema.Blueprint) {
			for _, column := range columns {
				table.Index(column)
			}
		})
		if err != nil {
			return err
		}
	}

	return nil
}
