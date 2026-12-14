package hr_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

type leaveTypes struct {
	annual, sick, unpaid int64
}

// leaveSetup links a waiter's login to the shop's employee and loads the starting leave types.
func leaveSetup(t *testing.T) (shop, models.User, leaveTypes) {
	t.Helper()
	s := newShop(t)
	waiter := s.client.Create(factories.User, factories.Role(models.RoleWaiter))
	if err := model.Update(s.client.Context(), &s.employee, map[string]any{"user_id": waiter.ID}); err != nil {
		t.Fatal(err)
	}

	type list struct {
		Data []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	var types leaveTypes
	for _, item := range s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/leave-types").AssertOK().AssertJSONCount("data", 3).JSON[list]().Data {
		switch item.Name {
		case "Annual leave":
			types.annual = item.ID
		case "Sick leave":
			types.sick = item.ID
		case "Unpaid leave":
			types.unpaid = item.ID
		}
	}

	return s, waiter, types
}

func leaveBody(typeID int64, start, end string, days int) map[string]any {
	return map[string]any{"leave_type_id": typeID, "start_date": start, "end_date": end, "days": days}
}

func TestLeaveAccessAndLeaveTypes(t *testing.T) {
	s, waiter, types := leaveSetup(t)
	stranger := s.client.Create(factories.User, factories.Role(models.RoleKitchen))

	s.client.GetJSON("/api/v1/my/leave").AssertUnauthorized()
	s.client.ActingAs(&stranger).GetJSON("/api/v1/my/leave").AssertOK().AssertJSONPath("data.linked", false)
	s.client.ActingAs(&stranger).PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-21", "2026-12-22", 2)).AssertConflict()

	s.client.ActingAs(&waiter).GetJSON("/api/v1/hr/leave").AssertForbidden()
	s.client.ActingAs(&waiter).GetJSON("/api/v1/hr/leave-types").AssertForbidden()
	s.client.ActingAs(&s.manager).PostJSON("/api/v1/hr/leave-types", map[string]any{"name": "Study", "is_paid": true, "is_active": true}).AssertForbidden()

	// The owner adds and edits types; "no limit" is a missing days_per_year.
	id := s.client.ActingAs(&s.owner).PostJSON("/api/v1/hr/leave-types", map[string]any{"name": "Study leave", "days_per_year": 3, "is_paid": true, "is_active": true}).
		AssertCreated().AssertJSONPath("data.days_per_year", 3).JSON[created]().Data.ID
	s.client.ActingAs(&s.owner).PutJSON("/api/v1/hr/leave-types/"+id2s(id), map[string]any{"name": "Study leave", "is_paid": false, "is_active": false}).
		AssertOK().AssertJSONPath("data.days_per_year", nil).AssertJSONPath("data.is_active", false)
	s.client.ActingAs(&s.owner).PostJSON("/api/v1/hr/leave-types", map[string]any{}).AssertUnprocessable().AssertInvalid("name", "is_paid", "is_active")

	// A switched-off type cannot be requested.
	s.client.ActingAs(&waiter).PostJSON("/api/v1/my/leave", leaveBody(id, "2026-12-21", "2026-12-21", 1)).AssertUnprocessable().AssertInvalid("leave_type_id")
}

func id2s(v int64) string { return id(v) }

func TestRequestingLeaveIsCheckedAgainstDatesClashesAndTheAllowance(t *testing.T) {
	s, waiter, types := leaveSetup(t)
	as := s.client.ActingAs(&waiter)

	as.PostJSON("/api/v1/my/leave", map[string]any{}).AssertUnprocessable().AssertInvalid("leave_type_id", "start_date", "end_date", "days")
	as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-13", "2026-12-14", 1)).AssertUnprocessable().AssertInvalid("start_date")
	as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-22", "2026-12-21", 1)).AssertUnprocessable().AssertInvalid("end_date")
	as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2028-01-01", "2028-01-02", 1)).AssertUnprocessable().AssertInvalid("end_date")
	as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-21", "2026-12-23", 4)).AssertUnprocessable().AssertInvalid("days")
	as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-21", "2026-12-21", 0)).AssertUnprocessable().AssertInvalid("days")
	as.PostJSON("/api/v1/my/leave", leaveBody(999, "2026-12-21", "2026-12-21", 1)).AssertUnprocessable().AssertInvalid("leave_type_id")

	as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-21", "2026-12-23", 3)).AssertCreated().
		AssertJSONPath("data.status", models.LeavePending).
		AssertJSONPath("data.leave_type", "Annual leave").
		AssertJSONPath("data.employee_name", "Aisyah")
	as.GetJSON("/api/v1/my/leave").AssertOK().
		AssertJSONPath("data.linked", true).
		AssertJSONPath("data.balances.0.entitled", 8).
		AssertJSONPath("data.balances.0.pending", 3).
		AssertJSONPath("data.balances.0.remaining", 5).
		AssertJSONCount("data.requests", 1)

	// Overlapping dates, even for another type, and asking for more than is left are both refused.
	as.PostJSON("/api/v1/my/leave", leaveBody(types.sick, "2026-12-23", "2026-12-24", 1)).AssertUnprocessable().AssertInvalid("start_date")
	as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-28", "2027-01-02", 6)).AssertUnprocessable().AssertInvalid("days")
	as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-28", "2026-12-30", 3)).AssertCreated()

	// A type with no limit never runs out.
	as.PostJSON("/api/v1/my/leave", leaveBody(types.unpaid, "2027-02-01", "2027-02-20", 20)).AssertCreated()
}

func TestManagersApproveAndRejectAndPeopleCanCancelWhatIsStillWaiting(t *testing.T) {
	s, waiter, types := leaveSetup(t)
	as := s.client.ActingAs(&waiter)
	manager := s.client.ActingAs(&s.manager)
	first := as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-21", "2026-12-23", 3)).AssertCreated().JSON[created]().Data.ID
	second := as.PostJSON("/api/v1/my/leave", leaveBody(types.sick, "2026-12-28", "2026-12-28", 1)).AssertCreated().JSON[created]().Data.ID
	third := as.PostJSON("/api/v1/my/leave", leaveBody(types.sick, "2026-12-30", "2026-12-30", 1)).AssertCreated().JSON[created]().Data.ID

	manager.GetJSON("/api/v1/hr/leave").AssertOK().AssertJSONCount("data.pending", 3).AssertJSONCount("data.decided", 0)

	as.PutJSON("/api/v1/hr/leave/"+id(first), map[string]any{"decision": "approved"}).AssertForbidden()
	manager.PutJSON("/api/v1/hr/leave/"+id(first), map[string]any{"decision": "maybe"}).AssertUnprocessable().AssertInvalid("decision")
	manager.PutJSON("/api/v1/hr/leave/"+id(first), map[string]any{"decision": "approved", "note": "Enjoy"}).AssertOK().
		AssertJSONPath("data.status", models.LeaveApproved).
		AssertJSONPath("data.decision_note", "Enjoy")
	manager.PutJSON("/api/v1/hr/leave/"+id(first), map[string]any{"decision": "rejected"}).AssertConflict()
	manager.PutJSON("/api/v1/hr/leave/"+id(second), map[string]any{"decision": "rejected", "note": "Short staffed"}).AssertOK().
		AssertJSONPath("data.status", models.LeaveRejected)

	// Approved days count as used; rejected days come back.
	as.GetJSON("/api/v1/my/leave").AssertOK().
		AssertJSONPath("data.balances.0.used", 3).
		AssertJSONPath("data.balances.0.remaining", 5).
		AssertJSONPath("data.balances.1.pending", 1).
		AssertJSONPath("data.balances.1.used", 0)
	manager.GetJSON("/api/v1/hr/leave").AssertOK().AssertJSONCount("data.pending", 1).AssertJSONCount("data.decided", 2)

	// Cancelling: own and pending only.
	other := s.client.Create(factories.User, factories.Role(models.RoleWaiter))
	s.client.ActingAs(&other).DeleteJSON("/api/v1/my/leave/"+id(third), nil).AssertNotFound()
	as.DeleteJSON("/api/v1/my/leave/"+id(first), nil).AssertConflict()
	as.DeleteJSON("/api/v1/my/leave/"+id(third), nil).AssertNoContent()
	as.DeleteJSON("/api/v1/my/leave/"+id(third), nil).AssertConflict()
	manager.GetJSON("/api/v1/hr/leave").AssertOK().AssertJSONCount("data.pending", 0)

	audits, err := model.Query[models.HrAuditEntry]().WhereEq("action", "leave_approved").Get(s.client.Context())
	if err != nil || len(audits) != 1 {
		t.Errorf("leave approval audit = %+v, %v", audits, err)
	}
}

func TestApprovalIsCheckedAgainAndApprovedLeaveShowsOnTheRoster(t *testing.T) {
	s, waiter, types := leaveSetup(t)
	as := s.client.ActingAs(&waiter)
	manager := s.client.ActingAs(&s.manager)
	request := as.PostJSON("/api/v1/my/leave", leaveBody(types.annual, "2026-12-21", "2026-12-23", 3)).AssertCreated().JSON[created]().Data.ID

	// The owner cuts the allowance after the request was made, so approving would now go over it.
	s.client.ActingAs(&s.owner).PutJSON("/api/v1/hr/leave-types/"+id(types.annual), map[string]any{"name": "Annual leave", "days_per_year": 2, "is_paid": true, "is_active": true}).AssertOK()
	manager.PutJSON("/api/v1/hr/leave/"+id(request), map[string]any{"decision": "approved"}).AssertUnprocessable().AssertInvalid("days")
	s.client.ActingAs(&s.owner).PutJSON("/api/v1/hr/leave-types/"+id(types.annual), map[string]any{"name": "Annual leave", "days_per_year": 8, "is_paid": true, "is_active": true}).AssertOK()
	manager.PutJSON("/api/v1/hr/leave/"+id(request), map[string]any{"decision": "approved"}).AssertOK()

	manager.GetJSON("/api/v1/hr/roster?week=2026-12-21").AssertOK().
		AssertJSONCount("data.leave", 1).
		AssertJSONPath("data.leave.0.leave_type", "Annual leave").
		AssertJSONPath("data.leave.0.start_date", "2026-12-21")
	manager.GetJSON("/api/v1/hr/roster?week=2026-12-14").AssertOK().AssertJSONCount("data.leave", 0)
}
