package floorlayout

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/floor"
	"app/support"
)

type LayoutForm struct {
	EntranceX numeric.Decimal `json:"entrance_x"`
	EntranceY numeric.Decimal `json:"entrance_y"`
}

func (f *LayoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.EntranceX, rule.Required, rule.Between(0, 100)),
		rule.Field(&f.EntranceY, rule.Required, rule.Between(0, 100)),
	)
}

func Show(r *web.Request) *web.Response {
	layout, err := floor.CurrentLayout(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Layout(layout))
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[LayoutForm]()
	if err != nil {
		return web.Fail(err)
	}

	layout, err := floor.CurrentLayout(r)
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &layout, db.Values{"entrance_x": form.EntranceX, "entrance_y": form.EntranceY})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Layout(layout))
}
