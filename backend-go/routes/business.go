package routes

import (
	profile "app/handlers/business"
	"app/handlers/business/logo"
	"app/handlers/business/paymentqr"
)

func business(g Groups) {
	g.Auth.Get("/business/branding", profile.Branding)
	g.Auth.Get("/business/logo", logo.Show)
	g.PlaceOrders.Get("/business/payment-qr", paymentqr.Show)

	g.Workspace.Get("/business", profile.Show)
	g.Workspace.Put("/business", profile.Update)
	g.Workspace.Post("/business/logo", logo.Store)
	g.Workspace.Delete("/business/logo", logo.Destroy)
	g.Workspace.Post("/business/payment-qr", paymentqr.Store)
	g.Workspace.Delete("/business/payment-qr", paymentqr.Destroy)
}
