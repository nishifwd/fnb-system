// Package staffpasswords lets the owner set a new password for a teammate who
// forgot theirs. Changing it signs that person out everywhere.
package staffpasswords

import (
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

type ResetPassword struct {
	Password string `json:"password"`
}

func (f *ResetPassword) Rules() validation.Rules {
	return validation.For(f,
		support.PasswordRules(&f.Password),
	)
}

func Update(r *web.Request) *web.Response {
	staff, err := model.FromRoute[models.User](r, "staff")
	if err != nil {
		return web.Fail(err)
	}

	// The owner changes their own password with the current one, from the account menu.
	if staff.Role == models.RoleOwner {
		return web.JSON(map[string]string{"message": "Change the owner password from your own account."}).WithStatus(409)
	}

	form, err := r.Validate[ResetPassword]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &staff, db.Values{"password": hashed}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
