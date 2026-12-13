package ordering

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func PreviousStatus(status string) string {
	switch status {
	case models.OrderPreparing:
		return models.OrderPlaced
	case models.OrderReady:
		return models.OrderPreparing
	case models.OrderServed:
		return models.OrderReady
	default:
		return ""
	}
}

// Advance moves an order one step along the placed, preparing, ready, served
// workflow. It reports false when the order is no longer in the expected status.
func Advance(ctx context.Context, orderID int64, expected, status string) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		updated, err := model.Query[models.Order]().
			WhereEq("id", orderID).WhereEq("status", expected).
			Update(ctx, db.Values{"status": status})
		if err != nil || updated == 0 {
			return false, err
		}

		// Lines a waiter already served stay served; serving the order serves whatever is left.
		lines := model.Query[models.OrderItem]().WhereEq("order_id", orderID)
		if status != models.OrderServed {
			lines = lines.WhereNe("status", models.OrderServed)
		}
		_, err = lines.Update(ctx, db.Values{"status": status})

		return true, err
	})
}

// AdvanceStation moves the food or drink lines of an order together and derives
// the order status from every line. It reports false when the station has changed.
func AdvanceStation(ctx context.Context, orderID int64, drinks bool, expected, status string) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		order, err := model.Query[models.Order]().LockForUpdate().Find(ctx, orderID)
		if err != nil || order.Status == models.OrderServed {
			return false, err
		}

		station := model.Query[models.OrderItem]().WhereEq("order_id", orderID).WhereEq("is_drink", drinks)
		stationItems, err := station.Get(ctx)
		if err != nil || len(stationItems) == 0 {
			return false, err
		}
		for _, item := range stationItems {
			// Items ticked off one by one are already ready, so finishing the station is still allowed.
			alreadyDone := status == models.OrderReady && (item.Status == models.OrderReady || item.Status == models.OrderServed)
			if item.Status != expected && !alreadyDone {
				return false, nil
			}
		}

		pending := model.Query[models.OrderItem]().WhereEq("order_id", orderID).WhereEq("is_drink", drinks).WhereNe("status", models.OrderServed)
		if _, err := pending.Update(ctx, db.Values{"status": status}); err != nil {
			return false, err
		}
		items, err := model.Query[models.OrderItem]().WhereEq("order_id", orderID).Get(ctx)
		if err != nil {
			return false, err
		}

		_, err = model.Query[models.Order]().WhereEq("id", orderID).Update(ctx, db.Values{"status": derivedStatus(items)})

		return true, err
	})
}

// SetItemStatus ticks one line of a started order as made (ready) or back to preparing, and derives the
// order status again. It reports false when the line is not started yet, already served, or the order has been served.
func SetItemStatus(ctx context.Context, orderID, itemID int64, status string) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		order, err := model.Query[models.Order]().LockForUpdate().Find(ctx, orderID)
		if err != nil || order.Status == models.OrderServed {
			return false, err
		}

		item, err := model.Query[models.OrderItem]().WhereEq("id", itemID).WhereEq("order_id", orderID).First(ctx)
		if err != nil {
			return false, err
		}
		if item.Status == models.OrderPlaced || item.Status == models.OrderServed {
			return false, nil
		}

		if _, err := model.Query[models.OrderItem]().WhereEq("id", itemID).Update(ctx, db.Values{"status": status}); err != nil {
			return false, err
		}
		items, err := model.Query[models.OrderItem]().WhereEq("order_id", orderID).Get(ctx)
		if err != nil {
			return false, err
		}

		_, err = model.Query[models.Order]().WhereEq("id", orderID).Update(ctx, db.Values{"status": derivedStatus(items)})

		return true, err
	})
}

// ServeItem lets a waiter mark one made line as served to the guest, or undo that. Serving the last
// line serves the whole order. It reports false when the line is not ready yet (or not served, when
// undoing) or the order is already served, and whether the order itself became served.
func ServeItem(ctx context.Context, orderID, itemID int64, served bool) (changed, orderServed bool, err error) {
	type result struct{ changed, orderServed bool }
	out, err := db.TransactionValue(ctx, func(ctx context.Context) (result, error) {
		order, err := model.Query[models.Order]().LockForUpdate().Find(ctx, orderID)
		if err != nil || order.Status == models.OrderServed {
			return result{}, err
		}

		item, err := model.Query[models.OrderItem]().WhereEq("id", itemID).WhereEq("order_id", orderID).First(ctx)
		if err != nil {
			return result{}, err
		}
		from, to := models.OrderReady, models.OrderServed
		if !served {
			from, to = models.OrderServed, models.OrderReady
		}
		if item.Status != from {
			return result{}, nil
		}

		if _, err := model.Query[models.OrderItem]().WhereEq("id", itemID).Update(ctx, db.Values{"status": to}); err != nil {
			return result{}, err
		}
		items, err := model.Query[models.OrderItem]().WhereEq("order_id", orderID).Get(ctx)
		if err != nil {
			return result{}, err
		}

		next := derivedStatus(items)
		_, err = model.Query[models.Order]().WhereEq("id", orderID).Update(ctx, db.Values{"status": next})

		return result{changed: true, orderServed: next == models.OrderServed}, err
	})

	return out.changed, out.orderServed, err
}

// derivedStatus is served when every line is served, ready when every line is made (served or not),
// placed when none has started, and preparing otherwise.
func derivedStatus(items []models.OrderItem) string {
	ready, placed, served := true, true, true
	for _, item := range items {
		ready = ready && (item.Status == models.OrderReady || item.Status == models.OrderServed)
		served = served && item.Status == models.OrderServed
		placed = placed && item.Status == models.OrderPlaced
	}

	switch {
	case served && len(items) > 0:
		return models.OrderServed
	case ready:
		return models.OrderReady
	case placed:
		return models.OrderPlaced
	default:
		return models.OrderPreparing
	}
}
