package routes

import (
	"app/handlers/diningtables"
	"app/handlers/floorareas"
	"app/handlers/floorlayout"
	"app/handlers/tablebatches"
	"app/handlers/tableqr"
	"app/handlers/tableqrrotations"
)

func floor(g Groups) {
	g.Workspace.Get("/areas", floorareas.Index)
	g.Workspace.Post("/areas", floorareas.Store)
	g.Workspace.Get("/areas/{floorArea}", floorareas.Show)
	g.Workspace.Put("/areas/{floorArea}", floorareas.Update)
	g.Workspace.Patch("/areas/{floorArea}", floorareas.Update)
	g.Workspace.Delete("/areas/{floorArea}", floorareas.Destroy)

	g.Workspace.Get("/layout", floorlayout.Show)
	g.Workspace.Put("/layout", floorlayout.Update)

	g.Workspace.Get("/tables", diningtables.Index)
	g.Workspace.Post("/tables", diningtables.Store)
	g.Workspace.Post("/tables/batch", tablebatches.Store)
	g.Workspace.Get("/tables/{diningTable}", diningtables.Show)
	g.Workspace.Put("/tables/{diningTable}", diningtables.Update)
	g.Workspace.Patch("/tables/{diningTable}", diningtables.Update)
	g.Workspace.Delete("/tables/{diningTable}", diningtables.Destroy)
	g.Workspace.Patch("/tables/{diningTable}/qr", tableqr.Update)
	g.Workspace.Post("/tables/{diningTable}/qr/rotate", tableqrrotations.Store)
}
