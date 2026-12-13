package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAttendanceTables(ctx context.Context) error {
	err := schema.Alter(ctx, "employees", func(table *schema.Blueprint) {
		table.String("pin_hash").Nullable()
		table.Integer("pin_failed_attempts").Default(0)
		table.Timestamp("pin_locked_until").Nullable()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "kiosk_devices", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("token_hash").Unique()
		table.Timestamp("last_seen_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "attendance_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("employee_id").Constrained().CascadeOnDelete()
		table.Integer("kiosk_device_id").Nullable()
		table.Timestamp("clock_in_at")
		table.Timestamp("clock_out_at").Nullable()
		table.String("clock_in_photo_path").Nullable()
		table.String("clock_out_photo_path").Nullable()
		table.Timestamp("original_clock_in_at").Nullable()
		table.Timestamp("original_clock_out_at").Nullable()
		table.Integer("corrected_by").Nullable()
		table.Timestamp("corrected_at").Nullable()
		table.String("correction_reason").Nullable()
		table.Timestamps()
		table.Index("clock_in_at")
	})
}
