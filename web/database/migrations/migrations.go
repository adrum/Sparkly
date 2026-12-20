package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_add_two_factor_columns_to_users_table", Run: addTwoFactorColumnsToUsersTable},
	{Name: "2026_12_13_100000_add_user_type_to_users_table", Run: addUserTypeToUsersTable},
	{Name: "2026_12_13_100001_create_apps_table", Run: createAppsTable},
	{Name: "2026_12_13_100002_create_app_feeds_table", Run: createAppFeedsTable},
	{Name: "2026_12_13_100003_create_builds_table", Run: createBuildsTable},
	{Name: "2026_12_13_100004_create_devices_table", Run: createDevicesTable},
	{Name: "2026_12_13_100005_create_push_subscriptions_table", Run: createPushSubscriptionsTable},
	{Name: "2026_12_13_100006_create_app_watches_table", Run: createAppWatchesTable},
	{Name: "2026_12_13_100007_create_install_events_table", Run: createInstallEventsTable},
	{Name: "2026_12_19_100000_add_oidc_identity_to_users_table", Run: addOIDCIdentityToUsersTable},
	{Name: "2026_12_20_100000_add_avatar_to_users_table", Run: addAvatarToUsersTable},
	{Name: "2026_12_20_100001_index_foreign_keys", Run: indexForeignKeys},
}
