package stationstatuses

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
		rule.Field(&f.Status, rule.Required, rule.In(models.OrderPreparing, models.OrderReady)),
	)
}

func Update(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.WorkKitchen()); err != nil {
		return web.Fail(err)
	}
	station := r.PathValue("station")
	if station != "food" && station != "drinks" {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[UpdateStatus]()
	if err != nil {
		return web.Fail(err)
	}

	advanced, err := ordering.AdvanceStation(r, order.ID, station == "drinks", ordering.PreviousStatus(form.Status), form.Status)
	if err != nil {
		return web.Fail(err)
	}
	if !advanced {
		return web.Abortf(http.StatusConflict, "This station has changed. Refresh and try again.")
	}

	view, err := ordering.FindView(r, order.ID)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(view)
}
