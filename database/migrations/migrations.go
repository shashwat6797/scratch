package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "0001_01_01_000003_create_snippets_table", Run: createSnippetsTable},
	{Name: "0001_01_01_000004_add_avatar_to_users_table", Run: addAvatarToUsersTable},
	{Name: "0001_01_01_000005_add_uuid_to_users_and_snippets", Run: addUUIDToUsersAndSnippets},
	{Name: "0001_01_01_000006_add_encryption_to_snippets_table", Run: addEncryptionToSnippetsTable},
}
