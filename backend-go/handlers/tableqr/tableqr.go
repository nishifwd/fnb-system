package tableqr

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/floor"
	"app/models"
	"app/support"
)

type QRForm struct {
	Enabled *bool `json:"qr_enabled"`
}

func (f *QRForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Enabled, rule.Required),
	)
}

func Update(r *web.Request) *web.Response {
	table, err := model.FromRoute[models.DiningTable](r, "diningTable")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[QRForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &table, db.Values{"qr_enabled": *form.Enabled}); err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Table(table))
}
