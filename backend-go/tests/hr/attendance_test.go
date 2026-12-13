package hr_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/hr"
	"app/models"
	"app/tests"
)

type shop struct {
	client   *laraveltest.Client
	owner    models.User
	manager  models.User
	token    string
	employee models.Employee
}

func id(value int64) string { return strconv.FormatInt(value, 10) }

// newShop registers a tablet and an employee with PIN 1234.
func newShop(t *testing.T) shop {
	t.Helper()
	client := tests.New(t, laraveltest.FakeDisk("local")).WithHeader("Accept", "application/json")
	client.TravelTo(tests.At("2026-12-14 02:00:00"))
	owner := client.Create(factories.User)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))

	type registered struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	token := client.ActingAs(&owner).PostJSON("/api/v1/hr/kiosk-devices", map[string]any{"name": "Counter tablet"}).
		AssertCreated().AssertJSONMissingPath("data.device.token_hash").JSON[registered]().Data.Token

	employeeID := client.ActingAs(&owner).PostJSON("/api/v1/hr/employees", payload(nil)).AssertCreated().JSON[created]().Data.ID
	client.ActingAs(&owner).PutJSON("/api/v1/hr/employees/"+id(employeeID)+"/pin", map[string]any{"pin": "1234"}).AssertNoContent()
	employee, err := model.Find[models.Employee](client.Context(), employeeID)
	if err != nil {
		t.Fatal(err)
	}

	return shop{client: client, owner: owner, manager: manager, token: token, employee: employee}
}

func (s shop) punch(pin, action string, withPhoto bool) *webtest.Response {
	files := []webtest.File{}
	if withPhoto {
		files = append(files, webtest.FakeImage("photo", "me.png", 40, 40))
	}

	return s.client.WithHeader("X-Kiosk-Token", s.token).Upload("/api/v1/kiosk/punch", url.Values{
		"employee_id": {id(s.employee.ID)}, "pin": {pin}, "action": {action},
	}, files...)
}

func (s shop) entries(t *testing.T) []models.AttendanceEntry {
	t.Helper()
	entries, err := model.Query[models.AttendanceEntry]().OrderBy("id").Get(s.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return entries
}

func TestKioskNeedsARegisteredTablet(t *testing.T) {
	s := newShop(t)

	s.client.GetJSON("/api/v1/kiosk/people").AssertUnauthorized()
	s.client.WithHeader("X-Kiosk-Token", "not-a-real-token").GetJSON("/api/v1/kiosk/people").AssertUnauthorized()
	s.client.WithHeader("X-Kiosk-Token", s.token).GetJSON("/api/v1/kiosk/people").AssertOK().
		AssertJSONPath("data.device", "Counter tablet").
		AssertJSONCount("data.people", 1).
		AssertJSONPath("data.people.0.name", "Aisyah").
		AssertJSONPath("data.people.0.clocked_in", false).
		AssertJSONMissingPath("data.people.0.ic_number").
		AssertJSONMissingPath("data.people.0.pin_hash")

	s.client.Upload("/api/v1/kiosk/punch", url.Values{"employee_id": {id(s.employee.ID)}, "pin": {"1234"}, "action": {"in"}},
		webtest.FakeImage("photo", "me.png", 40, 40)).AssertUnauthorized()
	if len(s.entries(t)) != 0 {
		t.Fatal("an unregistered device recorded a punch")
	}
}

func TestOnlyOwnersRegisterAndRevokeTablets(t *testing.T) {
	s := newShop(t)

	s.client.ActingAs(&s.manager).PostJSON("/api/v1/hr/kiosk-devices", map[string]any{"name": "x"}).AssertForbidden()
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/kiosk-devices").AssertForbidden()
	s.client.ActingAs(&s.owner).PostJSON("/api/v1/hr/kiosk-devices", map[string]any{}).AssertUnprocessable().AssertInvalid("name")

	s.client.ActingAs(&s.owner).GetJSON("/api/v1/hr/kiosk-devices").AssertOK().
		AssertJSONCount("data", 1).AssertJSONMissingPath("data.0.token_hash")

	s.client.ActingAs(&s.owner).DeleteJSON("/api/v1/hr/kiosk-devices/1", nil).AssertNoContent()
	s.client.WithHeader("X-Kiosk-Token", s.token).GetJSON("/api/v1/kiosk/people").AssertUnauthorized()
}

func TestClockInAndOutUseServerTimePinAndPhoto(t *testing.T) {
	s := newShop(t)

	s.punch("1234", "in", true).AssertOK().AssertJSONPath("data.name", "Aisyah")
	entries := s.entries(t)
	if len(entries) != 1 || entries[0].ClockOutAt != nil || entries[0].ClockInPhotoPath == nil {
		t.Fatalf("expected one open entry with a photo, got %+v", entries)
	}
	if !entries[0].ClockInAt.Equal(s.client.Now()) {
		t.Errorf("clock in = %v, want the server time %v", entries[0].ClockInAt, s.client.Now())
	}
	s.client.Disk("local").AssertExists(*entries[0].ClockInPhotoPath)

	s.client.WithHeader("X-Kiosk-Token", s.token).GetJSON("/api/v1/kiosk/people").AssertOK().
		AssertJSONPath("data.people.0.clocked_in", true)

	s.client.TravelTo(tests.At("2026-12-14 10:30:00"))
	s.punch("1234", "out", true).AssertOK()
	entries = s.entries(t)
	if entries[0].ClockOutAt == nil || !entries[0].ClockOutAt.Equal(s.client.Now()) || entries[0].ClockOutPhotoPath == nil {
		t.Fatalf("clock out not recorded from the server clock: %+v", entries[0])
	}
}

func TestPunchNeedsAPhotoAndTheRightAction(t *testing.T) {
	s := newShop(t)

	s.punch("1234", "in", false).AssertUnprocessable().AssertInvalid("photo")
	s.punch("1234", "later", true).AssertUnprocessable().AssertInvalid("action")
	s.punch("1234", "out", true).AssertStatus(409)

	s.punch("1234", "in", true).AssertOK()
	s.punch("1234", "in", true).AssertStatus(409)
	if len(s.entries(t)) != 1 {
		t.Fatal("a double clock-in created a second entry")
	}
}

func TestWrongPinsLockTheEmployeeForAWhile(t *testing.T) {
	s := newShop(t)

	for i := 0; i < 5; i++ {
		s.punch("0000", "in", true).AssertUnprocessable().AssertInvalid("pin")
	}
	s.punch("1234", "in", true).AssertStatus(423)
	if len(s.entries(t)) != 0 {
		t.Fatal("a locked employee was clocked in")
	}

	s.client.TravelTo(tests.At("2026-12-14 02:20:00"))
	s.punch("1234", "in", true).AssertOK()
}

func TestEmployeesWithoutAPinOrNotWorkingCannotClockIn(t *testing.T) {
	s := newShop(t)
	other := s.client.ActingAs(&s.owner).PostJSON("/api/v1/hr/employees", payload(map[string]any{"name": "No Pin"})).AssertCreated().JSON[created]().Data.ID

	s.client.WithHeader("X-Kiosk-Token", s.token).GetJSON("/api/v1/kiosk/people").AssertOK().AssertJSONCount("data.people", 1)
	s.client.WithHeader("X-Kiosk-Token", s.token).Upload("/api/v1/kiosk/punch", url.Values{
		"employee_id": {id(other)}, "pin": {"1234"}, "action": {"in"},
	}, webtest.FakeImage("photo", "me.png", 40, 40)).AssertUnprocessable().AssertInvalid("pin")

	s.client.ActingAs(&s.owner).PutJSON("/api/v1/hr/employees/"+id(s.employee.ID), payload(map[string]any{"is_active": false})).AssertOK()
	s.punch("1234", "in", true).AssertUnprocessable()
	s.client.WithHeader("X-Kiosk-Token", s.token).GetJSON("/api/v1/kiosk/people").AssertOK().AssertJSONCount("data.people", 0)
}

func TestPinIsOwnerOnlyHashedAndValidated(t *testing.T) {
	s := newShop(t)
	path := "/api/v1/hr/employees/" + id(s.employee.ID) + "/pin"

	s.client.ActingAs(&s.manager).PutJSON(path, map[string]any{"pin": "4321"}).AssertForbidden()
	for _, bad := range []string{"", "12", "1234567", "12ab"} {
		s.client.ActingAs(&s.owner).PutJSON(path, map[string]any{"pin": bad}).AssertUnprocessable().AssertInvalid("pin")
	}

	if s.employee.PinHash == nil || *s.employee.PinHash == "1234" || strings.Contains(*s.employee.PinHash, "1234") {
		t.Errorf("the PIN was not hashed: %v", s.employee.PinHash)
	}
	s.client.ActingAs(&s.owner).GetJSON("/api/v1/hr/employees/"+id(s.employee.ID)).AssertOK().
		AssertJSONPath("data.has_pin", true).AssertJSONMissingPath("data.pin_hash")
}

func TestManagerSeesFlagsAndOpeningAPhotoIsAudited(t *testing.T) {
	s := newShop(t)
	s.punch("1234", "in", true).AssertOK()

	s.client.TravelTo(tests.At("2026-12-14 07:00:00"))
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/attendance?date=2026-12-14").AssertOK().
		AssertJSONCount("data.entries", 1).
		AssertJSONPath("data.entries.0.employee_name", "Aisyah").
		AssertJSONPath("data.entries.0.flags", []any{}).
		AssertJSONPath("data.entries.0.has_in_photo", true)

	s.client.TravelTo(tests.At("2026-12-14 15:30:00"))
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/attendance?date=2026-12-14").AssertOK().
		AssertJSONPath("data.entries.0.flags.0", hr.FlagLongShift)

	s.client.TravelTo(tests.At("2026-12-16 02:00:00"))
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/attendance?date=2026-12-16").AssertOK().
		AssertJSONCount("data.entries", 1).
		AssertJSONPath("data.entries.0.flags.0", hr.FlagMissingClockOut)

	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/attendance/1/photo/in").AssertOK().
		AssertHeaderContains("Cache-Control", "no-store")
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/attendance/1/photo/out").AssertNotFound()
	s.client.ActingAs(&s.manager).GetJSON("/api/v1/hr/attendance/1/photo/sideways").AssertNotFound()

	waiter := s.client.Create(factories.User, factories.Role(models.RoleWaiter))
	s.client.ActingAs(&waiter).GetJSON("/api/v1/hr/attendance").AssertForbidden()
	s.client.ActingAs(&waiter).GetJSON("/api/v1/hr/attendance/1/photo/in").AssertForbidden()
	s.client.GetJSON("/api/v1/hr/attendance").AssertUnauthorized()

	audits, err := model.Query[models.HrAuditEntry]().WhereEq("action", "viewed_photo").Get(s.client.Context())
	if err != nil || len(audits) != 1 || audits[0].ActorID == nil || *audits[0].ActorID != s.manager.ID {
		t.Errorf("photo audit = %+v, %v", audits, err)
	}
}

func TestCorrectionKeepsTheOriginalTimesAndNeedsAReason(t *testing.T) {
	s := newShop(t)
	s.punch("1234", "in", true).AssertOK()
	s.client.TravelTo(tests.At("2026-12-14 10:00:00"))
	s.punch("1234", "out", true).AssertOK()
	path := "/api/v1/hr/attendance/1"
	as := s.client.ActingAs(&s.manager)

	as.PutJSON(path, map[string]any{"clock_in_at": "2026-12-14T01:30:00Z", "clock_out_at": "2026-12-14T10:00:00Z"}).
		AssertUnprocessable().AssertInvalid("reason")
	as.PutJSON(path, map[string]any{"clock_in_at": "2026-12-14T09:30:00Z", "clock_out_at": "2026-12-14T09:00:00Z", "reason": "typo"}).
		AssertUnprocessable().AssertInvalid("clock_out_at")
	as.PutJSON(path, map[string]any{"clock_in_at": "2027-01-01T00:00:00Z", "reason": "typo"}).
		AssertUnprocessable().AssertInvalid("clock_in_at")

	as.PutJSON(path, map[string]any{"clock_in_at": "2026-12-14T01:30:00Z", "clock_out_at": "2026-12-14T09:00:00Z", "reason": "Forgot to clock in on time"}).
		AssertOK().
		AssertJSONPath("data.original_clock_in_at", "2026-12-14T02:00:00Z").
		AssertJSONPath("data.correction_reason", "Forgot to clock in on time").
		AssertJSONPath("data.flags.0", hr.FlagCorrected)

	as.PutJSON(path, map[string]any{"clock_in_at": "2026-12-14T01:45:00Z", "clock_out_at": "2026-12-14T09:00:00Z", "reason": "Second fix"}).
		AssertOK().AssertJSONPath("data.original_clock_in_at", "2026-12-14T02:00:00Z")
}

func TestManagerCanAddAMissedShiftOnlyWithAReason(t *testing.T) {
	s := newShop(t)
	as := s.client.ActingAs(&s.manager)
	body := map[string]any{"employee_id": s.employee.ID, "clock_in_at": "2026-12-13T01:00:00Z", "clock_out_at": "2026-12-13T09:00:00Z"}

	as.PostJSON("/api/v1/hr/attendance", body).AssertUnprocessable().AssertInvalid("reason")
	body["reason"] = "Kiosk was offline"
	as.PostJSON("/api/v1/hr/attendance", body).AssertCreated().AssertJSONPath("data.flags.0", hr.FlagCorrected)

	s.punch("1234", "in", true).AssertOK()
	as.PostJSON("/api/v1/hr/attendance", map[string]any{"employee_id": s.employee.ID, "clock_in_at": "2026-12-14T01:00:00Z", "reason": "x"}).AssertStatus(409)
}

func TestPhotosAreDeletedAfterNinetyDays(t *testing.T) {
	s := newShop(t)
	s.punch("1234", "in", true).AssertOK()
	s.client.TravelTo(tests.At("2026-12-14 10:00:00"))
	s.punch("1234", "out", true).AssertOK()
	entry := s.entries(t)[0]
	s.client.Disk("local").AssertExists(*entry.ClockInPhotoPath)

	s.client.TravelTo(tests.At("2027-03-10 02:00:00"))
	removed, err := hr.PrunePhotos(s.client.Context())
	if err != nil || removed != 0 {
		t.Fatalf("pruned %d photos before 90 days, err %v", removed, err)
	}

	s.client.TravelTo(tests.At("2027-03-15 02:00:00").Add(time.Hour))
	removed, err = hr.PrunePhotos(s.client.Context())
	if err != nil || removed != 2 {
		t.Fatalf("removed = %d, err %v, want both photos", removed, err)
	}
	s.client.Disk("local").AssertMissing(*entry.ClockInPhotoPath)
	after := s.entries(t)[0]
	if after.ClockInPhotoPath != nil || after.ClockOutPhotoPath != nil {
		t.Errorf("photo paths were kept: %+v", after)
	}
}
