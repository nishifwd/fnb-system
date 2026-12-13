package employees

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type PinForm struct {
	Pin string `json:"pin"`
}

func (f *PinForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Pin, rule.Required, rule.Regex(`^\d{4,6}$`)))
}

// SetPin gives an employee a clock-in PIN, or replaces it. The PIN is stored hashed and never returned.
func SetPin(r *web.Request) *web.Response {
	employee, err := model.FromRoute[models.Employee](r, "employee")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PinForm]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Pin)
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &employee, db.Values{"pin_hash": hashed, "pin_failed_attempts": 0, "pin_locked_until": nil})
	if err != nil {
		return web.Fail(err)
	}

	if err := audit(r, employee.ID, "pin_set", nil); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
