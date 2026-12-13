package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOnlinePaymentsTable(ctx context.Context) error {
	return schema.Create(ctx, "online_payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("order_id").Constrained().CascadeOnDelete()
		table.String("bill_id").Unique()
		table.Text("url")
		table.Integer("amount_cents")
		table.String("status").Default("due")
		table.Timestamp("paid_at").Nullable()
		table.Timestamps()
	})
}
