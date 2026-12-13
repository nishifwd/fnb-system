package routes

import (
	members "app/handlers/staff"
	"app/handlers/staffpasswords"
)

func staff(g Groups) {
	g.Staff.Get("/staff", members.Index)
	g.Staff.Post("/staff", members.Store)
	g.Staff.Put("/staff/{staff}", members.Update)
	g.Staff.Delete("/staff/{staff}", members.Destroy)
	g.Staff.Put("/staff/{staff}/password", staffpasswords.Update)
}
