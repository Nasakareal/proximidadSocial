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
}
