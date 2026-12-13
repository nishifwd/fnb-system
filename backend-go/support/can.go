package support

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/models"
)

// Can is route middleware that requires the logged-in user to hold an ability.
type Can struct {
	Ability auth.Ability[models.User]
}

func (c Can) Handle(r *web.Request, next web.Next) *web.Response {
	if err := auth.Authorize(r, c.Ability); err != nil {
		return web.Fail(err)
	}

	return next(r)
}
