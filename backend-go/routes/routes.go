package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/passwords"
	"app/handlers/sessions"
	"app/models"
	"app/support"
)

// Groups are the /api/v1 routers each domain registers its routes on. The React
// app uses the session cookie and CSRF token, so every group lives in the web group.
type Groups struct {
	Public      *routing.Router // no login
	Auth        *routing.Router // any signed-in staff
	PlaceOrders *routing.Router // owner, manager, waiter
	Staff       *routing.Router // owner only (manage-staff)
	Workspace   *routing.Router // owner, manager (manage-workspace)
	HR          *routing.Router // owner (manage-hr): sensitive HR data and changes
	HRView      *routing.Router // owner, manager (approve-hr): employee list without sensitive fields
}

func Web(route *routing.Router, cfg *config.Config) {
	api := route.Prefix("/api/v1")
	authed := api.Middleware(auth.Authenticate{})

	groups := Groups{
		Public:      api,
		Auth:        authed,
		PlaceOrders: authed.Middleware(support.Can{Ability: models.PlaceOrders()}),
		Staff:       authed.Middleware(support.Can{Ability: models.ManageStaff()}),
		Workspace:   authed.Middleware(support.Can{Ability: models.ManageWorkspace()}),
		HR:          authed.Middleware(support.Can{Ability: models.ManageHR()}),
		HRView:      authed.Middleware(support.Can{Ability: models.ApproveHR()}),
	}

	api.Get("/health", health)
	api.Get("/auth/csrf", sessions.Token)
	api.Middleware(support.Login).Post("/auth/login", sessions.Store)
	authed.Get("/auth/me", sessions.Show)
	authed.Post("/auth/logout", sessions.Destroy)
	authed.Put("/auth/password", passwords.Update)

	business(groups)
	menu(groups)
	floor(groups)
	service(groups)
	billing(groups)
	reservations(groups)
	storefront(groups)
	chat(groups)
	staff(groups)
	hr(groups)
}

func health(*web.Request) *web.Response {
	return web.JSON(map[string]string{"status": "ok", "service": "fnb-system"})
}
