package routes

import reservationhandlers "app/handlers/reservations"

func reservations(g Groups) {
	g.PlaceOrders.Get("/reservations", reservationhandlers.Index)
	g.PlaceOrders.Post("/reservations", reservationhandlers.Store)
	g.PlaceOrders.Patch("/reservations/{reservation}/status", reservationhandlers.Update)
}
