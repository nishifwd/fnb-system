package ordering

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// OpenVisit returns the table's current visit, seating the table when it has none.
func OpenVisit(ctx context.Context, tableID int64) (models.TableVisit, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.TableVisit, error) {
		table, err := model.Query[models.DiningTable]().LockForUpdate().Find(ctx, tableID)
		if err != nil {
			return models.TableVisit{}, err
		}
		if table.ActiveVisitID != nil {
			return model.Find[models.TableVisit](ctx, *table.ActiveVisitID)
		}

		visit := models.TableVisit{DiningTableID: table.ID}
		if err := model.Create(ctx, &visit); err != nil {
			return models.TableVisit{}, err
		}
		if err := model.Update(ctx, &table, db.Values{"active_visit_id": visit.ID}); err != nil {
			return models.TableVisit{}, err
		}

		return visit, nil
	})
}

// CloseVisit ends a visit and frees its table.
func CloseVisit(ctx context.Context, visit models.TableVisit) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, &visit, db.Values{"closed_at": date.Now(ctx)}); err != nil {
			return err
		}

		_, err := model.Query[models.DiningTable]().
			WhereEq("id", visit.DiningTableID).
			WhereEq("active_visit_id", visit.ID).
			Update(ctx, db.Values{"active_visit_id": nil})

		return err
	})
}

// CloseIfSettled ends the visit once it has orders and every one is paid and served.
func CloseIfSettled(ctx context.Context, visitID int64) (bool, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (bool, error) {
		visit, err := model.Find[models.TableVisit](ctx, visitID)
		if err != nil {
			return false, err
		}
		table, err := model.Query[models.DiningTable]().LockForUpdate().Find(ctx, visit.DiningTableID)
		if err != nil {
			return false, err
		}
		if visit.ClosedAt != nil || table.ActiveVisitID == nil || *table.ActiveVisitID != visit.ID {
			return false, nil
		}

		orders := model.Query[models.Order]().WhereEq("table_visit_id", visit.ID)
		hasOrders, err := orders.Exists(ctx)
		if err != nil || !hasOrders {
			return false, err
		}
		unpaid, err := orders.WhereNull("paid_at").Exists(ctx)
		if err != nil || unpaid {
			return false, err
		}
		unserved, err := orders.WhereNe("status", models.OrderServed).Exists(ctx)
		if err != nil || unserved {
			return false, err
		}

		return true, CloseVisit(ctx, visit)
	})
}

// CustomerTable finds the table a QR token belongs to when guests may order from it.
func CustomerTable(ctx context.Context, token string) (models.DiningTable, error) {
	table, err := TableForToken(ctx, token)
	if err != nil {
		return models.DiningTable{}, err
	}
	if !table.QREnabled {
		return models.DiningTable{}, &web.Error{Status: http.StatusNotFound}
	}

	business, err := Business(ctx)
	if err != nil {
		return models.DiningTable{}, err
	}
	if ServiceModeOf(business) == models.Takeaway {
		return models.DiningTable{}, &web.Error{Status: http.StatusNotFound}
	}

	return table, nil
}

func TableForToken(ctx context.Context, token string) (models.DiningTable, error) {
	return model.Query[models.DiningTable]().WhereEq("qr_token", token).First(ctx)
}

// GuestOrder finds an order for a specific table and public order key.
func GuestOrder(ctx context.Context, tableID int64, key string) (models.Order, error) {
	return model.Query[models.Order]().WhereEq("dining_table_id", tableID).WhereEq("public_order_key", key).First(ctx)
}
