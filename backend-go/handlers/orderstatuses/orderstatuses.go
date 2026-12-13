package orderstatuses

import (
	"net/http"

	"go.laravel.com/auth"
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

func Update(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateStatus]()
	if err != nil {
		return web.Fail(err)
	}

	ability := models.WorkKitchen()
	if form.Status == models.OrderServed {
		ability = models.PlaceOrders()
	}
	if err := auth.Authorize(r, ability); err != nil {
		return web.Fail(err)
	}

	advanced, err := ordering.Advance(r, order.ID, ordering.PreviousStatus(form.Status), form.Status)
	if err != nil {
		return web.Fail(err)
	}
	if !advanced {
		return web.Abortf(http.StatusConflict, "The order status has changed. Refresh and try again.")
	}

	if form.Status == models.OrderServed && order.TableVisitID != nil {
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
