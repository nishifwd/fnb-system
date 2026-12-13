package routes

import (
	storefronthandlers "app/handlers/storefront"
	"app/support"
)

func storefront(g Groups) {
	g.Public.Middleware(support.CustomerCatalog).Get("/customer/store", storefronthandlers.Show)
	g.Public.Middleware(support.MenuImages).Get("/customer/store/logo", storefronthandlers.Logo)
}
