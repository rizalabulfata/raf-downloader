package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_16_000001_add_is_admin_to_users_table", Run: addIsAdminToUsersTable},
	{Name: "2026_12_16_000002_create_platforms_table", Run: createPlatformsTable},
	{Name: "2026_12_16_000003_create_telegram_users_table", Run: createTelegramUsersTable},
	{Name: "2026_12_16_000004_create_downloads_table", Run: createDownloadsTable},
	{Name: "2026_12_16_000005_create_telegram_updates_table", Run: createTelegramUpdatesTable},
	{Name: "2026_12_16_000006_create_app_settings_table", Run: createAppSettingsTable},
	{Name: "2026_12_17_000001_add_member_fields_to_users_table", Run: addMemberFieldsToUsersTable},
	{Name: "2026_12_17_000002_add_thumbnail_path_to_downloads_table", Run: addThumbnailPathToDownloadsTable},
	{Name: "2026_12_17_000003_add_progress_to_downloads_table", Run: addProgressToDownloadsTable},
}
