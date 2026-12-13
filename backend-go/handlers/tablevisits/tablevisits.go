package tablevisits

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/ordering"
	"app/support"
)

type opened struct {
	ID      int64 `json:"id"`
	TableID int64 `json:"table_id"`
}

func Store(r *web.Request) *web.Response {
	table, err := model.FromRoute[models.DiningTable](r, "diningTable")
	if err != nil {
		return web.Fail(err)
	}

	visit, err := ordering.OpenVisit(r, table.ID)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(opened{ID: visit.ID, TableID: table.ID})
}

func Destroy(r *web.Request) *web.Response {
	routed, err := model.FromRoute[models.DiningTable](r, "diningTable")
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		table, err := model.Query[models.DiningTable]().LockForUpdate().Find(ctx, routed.ID)
		if err != nil {
			return err
		}
		if table.ActiveVisitID == nil {
			return &web.Error{Status: http.StatusNotFound}
		}
		visit, err := model.Find[models.TableVisit](ctx, *table.ActiveVisitID)
		if err != nil {
			return err
		}

		unpaid, err := model.Query[models.Order]().WhereEq("table_visit_id", visit.ID).WhereNull("paid_at").Exists(ctx)
		if err != nil {
			return err
		}
		if unpaid {
			return web.Errorf(http.StatusConflict, "Record payment for every order at this table before clearing it.")
		}

		return ordering.CloseVisit(ctx, visit)
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
