package routes

import (
	"app/handlers/attendance"
	"app/handlers/employees"
	"app/handlers/kioskdevices"
	"app/handlers/leave"
	"app/handlers/myshifts"
	"app/handlers/roster"
	"app/support"
)

func hr(g Groups) {
	g.HRView.Get("/hr/employees", employees.Index)
	g.HRView.Get("/hr/employees/{employee}", employees.Show)

	g.HR.Post("/hr/employees", employees.Store)
	g.HR.Post("/hr/employees/import-staff", employees.ImportStaff)
	g.HR.Put("/hr/employees/{employee}", employees.Update)
	g.HR.Put("/hr/employees/{employee}/pin", employees.SetPin)
	g.HR.Delete("/hr/employees/{employee}", employees.Destroy)

	g.HR.Get("/hr/kiosk-devices", kioskdevices.Index)
	g.HR.Post("/hr/kiosk-devices", kioskdevices.Store)
	g.HR.Delete("/hr/kiosk-devices/{device}", kioskdevices.Destroy)

	g.HRView.Get("/hr/attendance", attendance.Index)
	g.HRView.Post("/hr/attendance", attendance.Store)
	g.HRView.Put("/hr/attendance/{entry}", attendance.Update)
	g.HRView.Get("/hr/attendance/{entry}/photo/{kind}", attendance.Photo)

	g.HRView.Get("/hr/roster", roster.Index)
	g.HRView.Post("/hr/roster/publish", roster.Publish)
	g.HRView.Post("/hr/roster/copy", roster.Copy)
	g.HRView.Post("/hr/shifts", roster.Store)
	g.HRView.Put("/hr/shifts/{shift}", roster.Update)
	g.HRView.Delete("/hr/shifts/{shift}", roster.Destroy)

	g.HRView.Get("/hr/leave", leave.Index)
	g.HRView.Put("/hr/leave/{leaveRequest}", leave.Decide)
	g.HRView.Get("/hr/leave-types", leave.TypesIndex)
	g.HR.Post("/hr/leave-types", leave.TypeStore)
	g.HR.Put("/hr/leave-types/{leaveType}", leave.TypeUpdate)

	g.Auth.Get("/my/shifts", myshifts.Index)
	g.Auth.Get("/my/leave", leave.Mine)
	g.Auth.Post("/my/leave", leave.Create)
	g.Auth.Delete("/my/leave/{leaveRequest}", leave.Cancel)

	kiosk := g.Public.Middleware(support.Kiosk)
	kiosk.Get("/kiosk/people", attendance.KioskPeople)
	kiosk.Post("/kiosk/punch", attendance.KioskPunch)
}
