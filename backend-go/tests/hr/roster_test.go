package hr_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/hr"
	"app/models"
	"app/tests"
)

// 2026-12-14 is a Monday. newShop's clock is 10:00 that morning in the shop's zone (UTC+8).
const monday = "2026-12-14"

func shiftBody(employeeID int64, day, start, end string) map[string]any {
	return map[string]any{"employee_id": employeeID, "work_date": day, "start_time": start, "end_time": end}
}

// flagsOn returns the flags of the first attendance entry on a day.
func flagsOn(t *testing.T, as *laraveltest.Client, day string) []any {
	t.Helper()
	type body struct {
		Data struct {
			Entries []struct {
				Flags []any `json:"flags"`
			} `json:"entries"`
		} `json:"data"`
	}
	out := as.GetJSON("/api/v1/hr/attendance?date=" + day).AssertOK().JSON[body]()
	if len(out.Data.Entries) == 0 {
		t.Fatal("no attendance entries")
	}

	return out.Data.Entries[0].Flags
}

func TestOnlyOwnerAndManagerPlanTheRoster(t *testing.T) {
	s := newShop(t)
	waiter := s.client.Create(factories.User, factories.Role(models.RoleWaiter))

	s.client.GetJSON("/api/v1/hr/roster").AssertUnauthorized()
	s.client.ActingAs(&waiter).GetJSON("/api/v1/hr/roster").AssertForbidden()
	s.client.ActingAs(&waiter).PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "09:00", "17:00")).AssertForbidden()
	s.client.ActingAs(&s.manager).PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "09:00", "17:00")).AssertCreated().
		AssertJSONPath("data.published_at", nil)
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/roster?week=2026-12-17").AssertOK().
		AssertJSONPath("data.week_start", monday).
		AssertJSONCount("data.dates", 7).
		AssertJSONCount("data.shifts", 1).
		AssertJSONPath("data.drafts", 1).
		AssertJSONPath("data.employees.0.name", "Aisyah").
		AssertJSONMissingPath("data.employees.0.rate_cents")
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/roster?week=2026-12-21").AssertOK().AssertJSONCount("data.shifts", 0)
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/roster?week=nonsense").AssertUnprocessable().AssertInvalid("week")
}

func TestShiftsAreValidated(t *testing.T) {
	s := newShop(t)
	as := s.client.ActingAs(&s.manager)

	as.PostJSON("/api/v1/hr/shifts", map[string]any{}).AssertUnprocessable().AssertInvalid("employee_id", "work_date", "start_time", "end_time")
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "9am", "17:00")).AssertUnprocessable().AssertInvalid("start_time")
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "17:00", "09:00")).AssertUnprocessable().AssertInvalid("end_time")
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "09:00", "09:00")).AssertUnprocessable().AssertInvalid("end_time")
	as.PostJSON("/api/v1/hr/shifts", shiftBody(999, monday, "09:00", "17:00")).AssertUnprocessable().AssertInvalid("employee_id")

	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "09:00", "13:00")).AssertCreated()
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "12:00", "17:00")).AssertUnprocessable().AssertInvalid("start_time")
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "13:00", "17:00")).AssertCreated()

	// Someone who has left cannot be rostered.
	if err := model.Update(s.client.Context(), &s.employee, map[string]any{"is_active": false}); err != nil {
		t.Fatal(err)
	}
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, "2026-12-15", "09:00", "17:00")).AssertUnprocessable().AssertInvalid("employee_id")
}

func TestShiftsCanBeChangedAndRemoved(t *testing.T) {
	s := newShop(t)
	as := s.client.ActingAs(&s.manager)
	first := as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "09:00", "13:00")).AssertCreated().JSON[created]().Data.ID
	second := as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "14:00", "18:00")).AssertCreated().JSON[created]().Data.ID

	// A shift may be edited without clashing with itself, but not into another one.
	as.PutJSON("/api/v1/hr/shifts/"+id(first), shiftBody(s.employee.ID, monday, "08:00", "13:00")).AssertOK().
		AssertJSONPath("data.start_time", "08:00")
	as.PutJSON("/api/v1/hr/shifts/"+id(first), shiftBody(s.employee.ID, monday, "08:00", "15:00")).AssertUnprocessable().AssertInvalid("start_time")
	as.PutJSON("/api/v1/hr/shifts/9999", shiftBody(s.employee.ID, monday, "08:00", "09:00")).AssertNotFound()

	as.DeleteJSON("/api/v1/hr/shifts/"+id(second), nil).AssertNoContent()
	as.DeleteJSON("/api/v1/hr/shifts/"+id(second), nil).AssertNotFound()
	s.client.AssertDatabaseMissing("shifts", map[string]any{"id": second})
}

func TestPublishingAWeekMakesDraftsVisibleOnlyThere(t *testing.T) {
	s := newShop(t)
	as := s.client.ActingAs(&s.manager)
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "09:00", "17:00")).AssertCreated()
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, "2026-12-21", "09:00", "17:00")).AssertCreated()

	as.PostJSON("/api/v1/hr/roster/publish", map[string]any{}).AssertUnprocessable().AssertInvalid("week")
	as.PostJSON("/api/v1/hr/roster/publish", map[string]any{"week": "2026-12-16"}).AssertOK().AssertJSONPath("data.published", 1)
	as.PostJSON("/api/v1/hr/roster/publish", map[string]any{"week": monday}).AssertOK().AssertJSONPath("data.published", 0)

	as.GetJSON("/api/v1/hr/roster?week="+monday).AssertOK().AssertJSONPath("data.drafts", 0)
	as.GetJSON("/api/v1/hr/roster?week=2026-12-21").AssertOK().AssertJSONPath("data.drafts", 1)
}

func TestCopyingAWeekCreatesDraftsAndSkipsClashesAndLeavers(t *testing.T) {
	s := newShop(t)
	as := s.client.ActingAs(&s.manager)
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "09:00", "13:00")).AssertCreated()
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, "2026-12-16", "09:00", "13:00")).AssertCreated()
	as.PostJSON("/api/v1/hr/roster/publish", map[string]any{"week": monday}).AssertOK()
	// Next Monday already has a clashing shift, so only Wednesday is copied.
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, "2026-12-21", "10:00", "12:00")).AssertCreated()

	as.PostJSON("/api/v1/hr/roster/copy", map[string]any{"from_week": monday, "to_week": monday}).AssertUnprocessable().AssertInvalid("to_week")
	as.PostJSON("/api/v1/hr/roster/copy", map[string]any{"from_week": monday, "to_week": "2026-12-23"}).AssertOK().
		AssertJSONPath("data.created", 1).
		AssertJSONPath("data.skipped", 1)

	as.GetJSON("/api/v1/hr/roster?week=2026-12-21").AssertOK().
		AssertJSONCount("data.shifts", 2).
		AssertJSONPath("data.drafts", 2).
		AssertJSONPath("data.shifts.1.work_date", "2026-12-23")
	s.client.AssertDatabaseHas("shifts", map[string]any{"work_date": "2026-12-23", "start_time": "09:00", "published_at": nil})

	if err := model.Update(s.client.Context(), &s.employee, map[string]any{"is_active": false}); err != nil {
		t.Fatal(err)
	}
	as.PostJSON("/api/v1/hr/roster/copy", map[string]any{"from_week": monday, "to_week": "2026-12-28"}).AssertOK().
		AssertJSONPath("data.created", 0).
		AssertJSONPath("data.skipped", 2)
}

func TestStaffSeeOnlyTheirOwnPublishedUpcomingShifts(t *testing.T) {
	s := newShop(t)
	as := s.client.ActingAs(&s.manager)
	waiter := s.client.Create(factories.User, factories.Role(models.RoleWaiter))
	other := s.client.Create(factories.User, factories.Role(models.RoleKitchen))

	s.client.GetJSON("/api/v1/my/shifts").AssertUnauthorized()
	s.client.ActingAs(&waiter).GetJSON("/api/v1/my/shifts").AssertOK().AssertJSONPath("data.linked", false).AssertJSONCount("data.shifts", 0)

	if err := model.Update(s.client.Context(), &s.employee, map[string]any{"user_id": waiter.ID}); err != nil {
		t.Fatal(err)
	}
	other2 := models.Employee{Name: "Someone Else", UserID: &other.ID, IsActive: true, EmploymentType: models.EmploymentFullTime, PayBasis: models.PayMonthly}
	if err := model.Create(s.client.Context(), &other2); err != nil {
		t.Fatal(err)
	}

	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, "2026-12-13", "09:00", "17:00")).AssertCreated() // yesterday
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "09:00", "17:00")).AssertCreated()
	as.PostJSON("/api/v1/hr/shifts", shiftBody(other2.ID, monday, "09:00", "17:00")).AssertCreated()
	as.PostJSON("/api/v1/hr/roster/publish", map[string]any{"week": "2026-12-07"}).AssertOK()
	as.PostJSON("/api/v1/hr/roster/publish", map[string]any{"week": monday}).AssertOK()
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, "2026-12-15", "09:00", "17:00")).AssertCreated() // draft

	s.client.ActingAs(&waiter).GetJSON("/api/v1/my/shifts").AssertOK().
		AssertJSONPath("data.linked", true).
		AssertJSONCount("data.shifts", 1).
		AssertJSONPath("data.shifts.0.work_date", monday)
}

func TestRosterFlagsLateLeftEarlyAndOffRosterOnlyForPublishedShifts(t *testing.T) {
	s := newShop(t)
	as := s.client.ActingAs(&s.manager)
	flags := func() []any { return flagsOn(t, as, monday) }

	// A draft shift flags nothing, and neither does a day nobody published a roster for.
	as.PostJSON("/api/v1/hr/shifts", shiftBody(s.employee.ID, monday, "08:00", "12:00")).AssertCreated()
	s.punch("1234", "in", true).AssertOK() // 10:00 local, two hours late for that shift
	if got := flags(); len(got) != 0 {
		t.Fatalf("draft flags = %v, want none", got)
	}

	as.PostJSON("/api/v1/hr/roster/publish", map[string]any{"week": monday}).AssertOK()
	if got := flags(); len(got) != 1 || got[0] != hr.FlagLate {
		t.Fatalf("flags = %v, want [late]", got)
	}

	// Leaving at 10:30 for a shift that ends at 12:00 is early.
	s.client.TravelTo(tests.At("2026-12-14 02:30:00"))
	s.punch("1234", "out", true).AssertOK()
	if got := flags(); len(got) != 2 || got[0] != hr.FlagLate || got[1] != hr.FlagLeftEarly {
		t.Fatalf("flags = %v, want [late left_early]", got)
	}
}

func TestClockingInWithoutAShiftIsOffRosterOnceTheDayHasARoster(t *testing.T) {
	s := newShop(t)
	as := s.client.ActingAs(&s.manager)
	flagsOf := func() []any { return flagsOn(t, as, monday) }
	s.punch("1234", "in", true).AssertOK()
	if got := flagsOf(); len(got) != 0 {
		t.Fatalf("no roster at all: flags = %v, want none", got)
	}

	// Someone else is rostered and published for the day, so Aisyah turning up unplanned stands out.
	colleague := models.Employee{Name: "Colleague", IsActive: true, EmploymentType: models.EmploymentFullTime, PayBasis: models.PayMonthly}
	if err := model.Create(s.client.Context(), &colleague); err != nil {
		t.Fatal(err)
	}
	as.PostJSON("/api/v1/hr/shifts", shiftBody(colleague.ID, monday, "09:00", "17:00")).AssertCreated()
	as.PostJSON("/api/v1/hr/roster/publish", map[string]any{"week": monday}).AssertOK()
	if got := flagsOf(); len(got) != 1 || got[0] != hr.FlagOffRoster {
		t.Fatalf("flags = %v, want [off_roster]", got)
	}
}
