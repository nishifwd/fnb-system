package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createLeaveTables stores leave types (with a yearly allowance) and the requests people make.
// Dates are plain text ("2026-12-24") on the shop's own calendar, like shifts.
func createLeaveTables(ctx context.Context) error {
	err := schema.Create(ctx, "leave_types", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Integer("days_per_year").Nullable()
		table.Boolean("is_paid").Default(true)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "leave_requests", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained().CascadeOnDelete()
		table.ForeignID("leave_type_id").Constrained()
		table.String("start_date")
		table.String("end_date")
		table.Integer("days")
		table.String("reason").Nullable()
		table.String("status").Default("pending")
		table.String("decision_note").Nullable()
		table.Integer("decided_by").Nullable()
		table.Timestamp("decided_at").Nullable()
		table.Timestamps()
		table.Index("start_date")
	})
}
