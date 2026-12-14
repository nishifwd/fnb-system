package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_10_000000_recreate_sessions_table", Run: recreateSessionsTable},
	{Name: "2026_12_11_000000_create_online_payments_table", Run: createOnlinePaymentsTable},
	{Name: "2026_12_12_000000_create_hr_tables", Run: createHrTables},
	{Name: "2026_12_12_000001_create_attendance_tables", Run: createAttendanceTables},
	{Name: "2026_12_13_000000_create_shifts_table", Run: createShiftsTable},
	{Name: "2026_12_13_000001_create_leave_tables", Run: createLeaveTables},
}
