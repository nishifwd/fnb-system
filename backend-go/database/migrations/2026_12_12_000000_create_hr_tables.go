package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createHrTables(ctx context.Context) error {
	err := schema.Create(ctx, "employees", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable().Unique().Constrained().NullOnDelete()
		table.String("name")
		table.String("position").Nullable()
		table.String("employment_type").Default("full_time")
		table.String("pay_basis").Default("monthly")
		table.Integer("rate_cents").Default(0)
		table.String("phone").Nullable()
		table.String("emergency_contact_name").Nullable()
		table.String("emergency_contact_phone").Nullable()
		table.String("ic_number").Nullable()
		table.String("bank_name").Nullable()
		table.String("bank_account").Nullable()
		table.Date("start_date").Nullable()
		table.Date("end_date").Nullable()
		table.Text("notes").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "hr_audit_entries", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("actor_id").Nullable()
		table.Integer("employee_id").Nullable()
		table.String("action")
		table.String("fields").Nullable()
		table.Timestamps()
	})
}
