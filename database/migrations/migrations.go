package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_08_234208_create_roles_table", Run: createRolesTable},
	{Name: "2026_12_08_234212_create_permissions_table", Run: createPermissionsTable},
	{Name: "2026_12_08_234216_create_role_user_table", Run: createRoleUserTable},
	{Name: "2026_12_08_234223_create_permission_role_table", Run: createPermissionRoleTable},
	{Name: "2026_12_08_234232_create_audit_logs_table", Run: createAuditLogsTable},
	{Name: "2026_12_09_000000_enforce_single_user_role", Run: enforceSingleUserRole},
	{Name: "2026_12_10_024903_create_activity_photos_table", Run: createActivityPhotosTable},
	{Name: "2026_12_10_024856_create_activities_table", Run: createActivitiesTable},
	{Name: "2026_12_10_024849_create_activity_types_table", Run: createActivityTypesTable},
	{Name: "2026_12_10_024844_create_activity_sectors_table", Run: createActivitySectorsTable},
	{Name: "2026_12_10_025635_seed_activity_catalogs_and_permissions", Run: seedActivityCatalogsAndPermissions},
	{Name: "2026_12_10_051054_add_address_to_activities_table", Run: addAddressToActivitiesTable},
	{Name: "2026_12_10_054431_add_legacy_poa_folio_to_activities_table", Run: addLegacyPoaFolioToActivitiesTable},
	{Name: "2026_12_10_223609_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
	{Name: "2026_12_11_010000_add_test_mode_to_activities", Run: addTestModeToActivities},
	{Name: "2026_12_11_010100_add_test_mode_to_activity_sectors", Run: addTestModeToActivitySectors},
	{Name: "2026_12_11_010200_add_test_mode_to_activity_types", Run: addTestModeToActivityTypes},
	{Name: "2026_12_11_010300_create_beta_testers_table", Run: createBetaTestersTable},
	{Name: "2026_12_11_010400_seed_beta_testing_access", Run: seedBetaTestingAccess},
	{Name: "2026_12_11_180000_add_activity_agenda_fields", Run: addActivityAgendaFields},
	{Name: "2026_12_11_190000_create_poa_goals", Run: createPoaGoals},
	{Name: "2026_12_11_190100_seed_operation_permissions", Run: seedOperationPermissions},
	{Name: "2026_12_11_200000_create_gender_cases", Run: createGenderCases},
	{Name: "2026_12_11_200100_seed_gender_permissions", Run: seedGenderPermissions},
	{Name: "2026_12_11_210000_create_citizen_attention", Run: createCitizenAttention},
}
