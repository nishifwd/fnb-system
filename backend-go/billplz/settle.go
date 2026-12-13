package billplz

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/billing"
	"app/models"
	"app/ordering"
	"app/services"
)

// Settle marks the order paid once Billplz confirms its bill. Callbacks repeat and the guest's return
// can arrive first, so only the first call for a bill does anything.
func Settle(ctx context.Context, payment models.OnlinePayment, paidCents int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		claimed, err := model.Query[models.OnlinePayment]().WhereEq("id", payment.ID).WhereEq("status", "due").
			Update(ctx, db.Values{"status": "paid", "paid_at": date.Now(ctx)})
		if err != nil || claimed == 0 {
			return err
		}

		order, err := model.Find[models.Order](ctx, payment.OrderID)
		if err != nil {
			return err
		}
		bill, err := billing.PreviewCurrent(ctx, order, 0)
		if err != nil {
			return err
		}
		if paidCents != payment.AmountCents || ordering.Cents(*bill.GrandTotal) != payment.AmountCents {
			return flag(ctx, payment, "mismatch")
		}

		values := billing.PaymentValues(ctx, bill, "online", &payment.BillID, 0)
		values["payment_verified_by"] = nil // nobody on staff verified this one; Billplz did
		settled, err := billing.SettleOrder(ctx, order.ID, values)
		if err != nil {
			return err
		}
		if !settled {
			return flag(ctx, payment, "duplicate") // already paid another way
		}
		if order.TableVisitID != nil {
			_, err = ordering.CloseIfSettled(ctx, *order.TableVisitID)
		}

		return err
	})
}

func flag(ctx context.Context, payment models.OnlinePayment, status string) error {
	_, err := model.Query[models.OnlinePayment]().WhereEq("id", payment.ID).Update(ctx, db.Values{"status": status})

	return err
}

// CancelOpen withdraws the open bills of orders staff just settled. The rows stay "due", so a payment
// that still arrives is flagged as a duplicate instead of being ignored.
func CancelOpen(ctx context.Context, orderIDs ...int64) {
	cfg := services.From(ctx).Billplz
	if !cfg.Enabled() {
		return
	}
	if len(orderIDs) == 0 {
		return
	}
	open, err := model.Query[models.OnlinePayment]().WhereIn("order_id", orderIDs).WhereEq("status", "due").Get(ctx)
	if err != nil {
		return
	}
	for _, payment := range open {
		Cancel(ctx, cfg, payment.BillID)
	}
}

// Issue explains, for staff, an online payment that could not be matched to the order. It is empty when all is well.
func Issue(ctx context.Context, orderID int64) string {
	rows, err := model.Query[models.OnlinePayment]().WhereEq("order_id", orderID).Get(ctx)
	if err != nil {
		return ""
	}
	for _, row := range rows {
		switch row.Status {
		case "duplicate":
			return "This order was also paid online (Billplz bill " + row.BillID + "). Refund the online payment in your Billplz dashboard."
		case "mismatch":
			return "An online payment (Billplz bill " + row.BillID + ") did not match this order's total, so the order was not marked paid. Check it in your Billplz dashboard."
		}
	}

	return ""
}
