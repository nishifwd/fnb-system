package routes

import (
	"app/handlers/billingorders"
	"app/handlers/dashboard"
	"app/handlers/orderpayments"
)

func billing(g Groups) {
	g.Auth.Get("/billing/orders", billingorders.Index)
	g.Auth.Get("/billing/orders/{order}", billingorders.Show)
	g.Auth.Post("/billing/orders/{order}/payment", orderpayments.Store)

	g.Workspace.Get("/dashboard", dashboard.Show)
}
