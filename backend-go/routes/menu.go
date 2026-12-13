package routes

import (
	"go.laravel.com/routing"

	"app/handlers/menucategories"
	"app/handlers/menuitemimages"
	"app/handlers/menuitems"
	"app/support"
)

func menu(g Groups) {
	g.Public.Middleware(support.MenuImages).Get("/items/{item}/image", menuitemimages.Show)

	g.Workspace.Resource("categories", routing.Resource{
		Index:   menucategories.Index,
		Store:   menucategories.Store,
		Show:    menucategories.Show,
		Update:  menucategories.Update,
		Destroy: menucategories.Destroy,
	})
	g.Workspace.Resource("items", routing.Resource{
		Index:   menuitems.Index,
		Store:   menuitems.Store,
		Show:    menuitems.Show,
		Update:  menuitems.Update,
		Destroy: menuitems.Destroy,
	})
	g.Workspace.Post("/items/{item}/image", menuitemimages.Store)
	g.Workspace.Delete("/items/{item}/image", menuitemimages.Destroy)
}
