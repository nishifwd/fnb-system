package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Login struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

func Token(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"data": map[string]string{"token": r.Session().Token()}})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.Invalid("email", "The email or password is incorrect.")
	}

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]any{
		"user":       user,
		"csrf_token": r.Session().Token(),
	}})
}

func Show(r *web.Request) *web.Response {
	return web.JSON(map[string]any{"data": models.CurrentUser(r)})
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]string{"csrf_token": r.Session().Token()}})
}
