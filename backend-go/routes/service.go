package routes

import (
	"go.laravel.com/middleware"

	"app/handlers/billplzcallbacks"
	"app/handlers/catalog"
	"app/handlers/customercatalog"
	"app/handlers/customerorders"
	"app/handlers/itemstatuses"
	"app/handlers/onlinepayments"
	"app/handlers/orders"
	"app/handlers/orderstatuses"
	"app/handlers/stationstatuses"
	"app/handlers/tablevisits"
	"app/handlers/visitbills"
	"app/handlers/visitpayments"
	"app/support"
)

func service(g Groups) {
	g.Public.Middleware(support.CustomerCatalog).Get("/customer/tables/{token}/catalog", customercatalog.Show)
	g.Public.Middleware(support.CustomerOrders).Post("/customer/tables/{token}/orders", customerorders.Store)
	g.Public.Middleware(support.CustomerStatus).Get("/customer/tables/{token}/orders/{orderKey}", customerorders.Show)

	g.Public.Middleware(support.CustomerPayment).Post("/customer/tables/{token}/orders/{orderKey}/pay-online", onlinepayments.Store)
	g.Public.Middleware(support.CustomerPayment).Post("/customer/tables/{token}/orders/{orderKey}/pay-online/confirm", onlinepayments.Confirm)
	g.Public.Post("/billplz/callback", billplzcallbacks.Store).Without(middleware.ValidateCSRFToken{})

	g.Auth.Get("/service/catalog", catalog.Show)
	g.Auth.Get("/orders", orders.Index)
	g.PlaceOrders.Post("/orders", orders.Store)
	g.Auth.Patch("/orders/{order}/status", orderstatuses.Update)
	g.Auth.Patch("/orders/{order}/stations/{station}/status", stationstatuses.Update)
	g.Auth.Patch("/orders/{order}/items/{item}/status", itemstatuses.Update)

	g.PlaceOrders.Post("/tables/{diningTable}/visit", tablevisits.Store)
	g.PlaceOrders.Delete("/tables/{diningTable}/visit", tablevisits.Destroy)
	g.PlaceOrders.Get("/table-visits/{tableVisit}/bill", visitbills.Show)
	g.PlaceOrders.Post("/table-visits/{tableVisit}/payment", visitpayments.Store)
}
