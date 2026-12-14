package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_13_000000_create_lab_tables", Run: createLabTables},
	{Name: "2026_12_13_000001_create_services_table", Run: createServicesTable},
	{Name: "2026_12_13_000002_create_app_tables", Run: createAppTables},
	{Name: "2026_12_14_000000_create_notification_tables", Run: createNotificationTables},
	{Name: "2026_12_14_000001_create_ports_table", Run: createPortsTable},
}
