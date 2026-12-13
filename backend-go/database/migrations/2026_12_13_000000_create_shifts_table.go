package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createShiftsTable stores the roster. The date and times are plain text in the shop's own clock
// ("2026-12-14", "09:00"), because a shift means "nine o'clock at the shop", whatever the server's zone is.
func createShiftsTable(ctx context.Context) error {
	return schema.Create(ctx, "shifts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained().CascadeOnDelete()
		table.String("work_date")
		table.String("start_time")
		table.String("end_time")
		table.String("note").Nullable()
		table.Timestamp("published_at").Nullable()
		table.Timestamps()
		table.Index("work_date")
	})
}
