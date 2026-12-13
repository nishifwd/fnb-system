package itemstatuses

import (
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/ordering"
	"app/support"
)

type UpdateStatus struct {
	Status string `json:"status"`
}

func (f *UpdateStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In(models.OrderPreparing, models.OrderReady, models.OrderServed)),
	)
}

// Update ticks one order line. The kitchen marks it made (ready) or undoes that (preparing); a waiter
// marks a made line served, or sets a served line back to ready when it was tapped by mistake.
func Update(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	itemID, err := strconv.ParseInt(r.PathValue("item"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UpdateStatus]()
	if err != nil {
		return web.Fail(err)
	}
	line, err := model.Query[models.OrderItem]().WhereEq("id", itemID).WhereEq("order_id", order.ID).First(r)
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	// Serving, or undoing a serve, is the waiter's job; making food is the kitchen's.
	serving := form.Status == models.OrderServed
	unserving := form.Status == models.OrderReady && line.Status == models.OrderServed
	ability := models.WorkKitchen()
	if serving || unserving {
		ability = models.PlaceOrders()
	}
	if err := auth.Authorize(r, ability); err != nil {
		return web.Fail(err)
	}

	var changed, orderServed bool
	if serving || unserving {
		changed, orderServed, err = ordering.ServeItem(r, order.ID, itemID, serving)
	} else {
		changed, err = ordering.SetItemStatus(r, order.ID, itemID, form.Status)
	}
	if db.IsNotFound(err) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if !changed {
		return web.Abortf(http.StatusConflict, "This item cannot be changed now. Refresh and try again.")
	}
	if orderServed && order.TableVisitID != nil {
		if _, err := ordering.CloseIfSettled(r, *order.TableVisitID); err != nil {
			return web.Fail(err)
		}
	}

	view, err := ordering.FindView(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(view)
}
