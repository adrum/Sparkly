package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBuildsTable(ctx context.Context) error {
	return schema.Create(ctx, "builds", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("app_feed_id").Constrained().CascadeOnDelete()
		table.ForeignID("app_id").Constrained().CascadeOnDelete()
		table.String("fingerprint").Length(64)
		table.String("title").Nullable()
		table.String("version")
		table.BigInteger("version_sort").Nullable()
		table.String("short_version").Nullable()
		table.String("channel").Nullable()
		table.String("bundle_id").Nullable()
		table.String("minimum_os_version").Nullable()
		table.LongText("release_notes").Nullable()
		table.Text("release_notes_url").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Text("enclosure_url")
		table.Text("enclosure_key").Nullable()
		table.BigInteger("enclosure_length").Nullable()
		table.String("artifact_type")
		table.Text("ed_signature").Nullable()
		table.JSONB("raw").Nullable()
		table.Timestamp("first_seen_at").Nullable()
		table.Timestamps()

		table.Unique("app_feed_id", "fingerprint")
		table.Index("app_id", "published_at")
	})
}
