package hr_test

import (
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type created struct {
	Data struct {
		ID int64 `json:"id"`
	} `json:"data"`
}

func payload(extra map[string]any) map[string]any {
	body := map[string]any{
		"name": "Aisyah", "employment_type": "full_time", "pay_basis": "monthly", "rate_cents": 300000,
		"ic_number": "900101-14-1234", "bank_name": "Maybank", "bank_account": "1122334455", "position": "Waiter",
	}
	for key, value := range extra {
		body[key] = value
	}
	return body
}

func TestOnlyOwnerAndManagerReachHRAndOnlyOwnerSeesSensitiveData(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	kitchen := client.Create(factories.User, factories.Role(models.RoleKitchen))

	client.GetJSON("/api/v1/hr/employees").AssertUnauthorized()
	client.ActingAs(&waiter).GetJSON("/api/v1/hr/employees").AssertForbidden()
	client.ActingAs(&kitchen).GetJSON("/api/v1/hr/employees").AssertForbidden()

	id := client.ActingAs(&owner).PostJSON("/api/v1/hr/employees", payload(nil)).AssertCreated().
		AssertJSONPath("data.ic_number", "900101-14-1234").
		AssertJSONPath("data.rate_cents", float64(300000)).
		JSON[created]().Data.ID
	path := "/api/v1/hr/employees/" + strconv.FormatInt(id, 10)

	client.ActingAs(&owner).GetJSON("/api/v1/hr/employees").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONMissingPath("data.0.ic_number").
		AssertJSONMissingPath("data.0.bank_account").
		AssertJSONMissingPath("data.0.rate_cents").
		AssertJSONMissingPath("data.0.notes")

	client.ActingAs(&owner).GetJSON(path).AssertOK().
		AssertJSONPath("data.ic_number", "900101-14-1234").
		AssertJSONPath("data.bank_account", "1122334455")

	as := client.ActingAs(&manager)
	as.GetJSON("/api/v1/hr/employees").AssertOK().AssertJSONCount("data", 1)
	as.GetJSON(path).AssertOK().
		AssertJSONPath("data.name", "Aisyah").
		AssertJSONMissingPath("data.ic_number").
		AssertJSONMissingPath("data.bank_account").
		AssertJSONMissingPath("data.rate_cents")
	as.PostJSON("/api/v1/hr/employees", payload(nil)).AssertForbidden()
	as.PutJSON(path, payload(nil)).AssertForbidden()
	as.DeleteJSON(path, nil).AssertForbidden()
	as.PostJSON("/api/v1/hr/employees/import-staff", nil).AssertForbidden()
}

func TestEmployeeIsValidated(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	as := client.ActingAs(&owner)

	as.PostJSON("/api/v1/hr/employees", map[string]any{}).AssertUnprocessable().
		AssertInvalid("name", "employment_type", "pay_basis")
	as.PostJSON("/api/v1/hr/employees", payload(map[string]any{"employment_type": "casual", "pay_basis": "weekly", "rate_cents": -1})).
		AssertUnprocessable().AssertInvalid("employment_type", "pay_basis", "rate_cents")
	as.PostJSON("/api/v1/hr/employees", payload(map[string]any{"start_date": "01/02/2026"})).
		AssertUnprocessable().AssertInvalid("start_date")
	as.PostJSON("/api/v1/hr/employees", payload(map[string]any{"start_date": "2026-05-01", "end_date": "2026-04-01"})).
		AssertUnprocessable().AssertInvalid("end_date")
	as.PostJSON("/api/v1/hr/employees", payload(map[string]any{"user_id": 9999})).
		AssertUnprocessable().AssertInvalid("user_id")
}

func TestLoginCanBelongToOnlyOneEmployee(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	as := client.ActingAs(&owner)

	first := as.PostJSON("/api/v1/hr/employees", payload(map[string]any{"user_id": waiter.ID})).AssertCreated().
		AssertJSONPath("data.login_email", waiter.Email).JSON[created]().Data.ID
	as.PostJSON("/api/v1/hr/employees", payload(map[string]any{"name": "Other", "user_id": waiter.ID})).
		AssertUnprocessable().AssertInvalid("user_id")

	as.PutJSON("/api/v1/hr/employees/"+strconv.FormatInt(first, 10), payload(map[string]any{"user_id": waiter.ID, "name": "Renamed"})).
		AssertOK().AssertJSONPath("data.name", "Renamed")
}

func TestOwnerUpdatesAndRemovesEmployeesAndBlankFieldsBecomeNull(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	as := client.ActingAs(&owner)

	id := as.PostJSON("/api/v1/hr/employees", payload(nil)).AssertCreated().JSON[created]().Data.ID
	path := "/api/v1/hr/employees/" + strconv.FormatInt(id, 10)

	as.PutJSON(path, payload(map[string]any{"position": "  ", "pay_basis": "hourly", "rate_cents": 1200, "is_active": false, "ic_number": ""})).
		AssertOK().
		AssertJSONPath("data.position", nil).
		AssertJSONPath("data.ic_number", nil).
		AssertJSONPath("data.pay_basis", "hourly").
		AssertJSONPath("data.is_active", false)

	stored, err := model.Find[models.Employee](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	if stored.IsActive || stored.PayBasis != models.PayHourly || stored.RateCents != 1200 || stored.Position != nil || stored.ICNumber != nil {
		t.Errorf("the update was not saved to the database: %+v", stored)
	}

	as.DeleteJSON(path, nil).AssertNoContent()
	client.AssertDatabaseMissing("employees", db.Values{"id": id})
	as.GetJSON(path).AssertNotFound()
}

func TestSensitiveReadsAndChangesAreAuditedWithoutValues(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	as := client.ActingAs(&owner)

	id := as.PostJSON("/api/v1/hr/employees", payload(nil)).AssertCreated().JSON[created]().Data.ID
	path := "/api/v1/hr/employees/" + strconv.FormatInt(id, 10)

	as.GetJSON(path).AssertOK()
	client.ActingAs(&manager).GetJSON(path).AssertOK()
	as.PutJSON(path, payload(map[string]any{"rate_cents": 350000, "name": "Aisyah B"})).AssertOK()

	entries, err := model.Query[models.HrAuditEntry]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 {
		t.Fatalf("expected created, viewed and updated entries, got %d: %+v", len(entries), entries)
	}
	for i, action := range []string{"created", "viewed", "updated"} {
		if entries[i].Action != action || entries[i].ActorID == nil || *entries[i].ActorID != owner.ID {
			t.Errorf("entry %d = %+v, want %s by the owner", i, entries[i], action)
		}
	}
	if entries[2].Fields == nil || *entries[2].Fields != "name,rate_cents" {
		t.Errorf("updated fields = %v, want name,rate_cents", entries[2].Fields)
	}
	for _, entry := range entries {
		if entry.Fields != nil && (strings.Contains(*entry.Fields, "900101") || strings.Contains(*entry.Fields, "1122334455")) {
			t.Errorf("audit entry leaked a value: %s", *entry.Fields)
		}
	}
}

func TestImportStaffCreatesAnEmployeePerLoginOnce(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	client.Create(factories.User, factories.Role(models.RoleWaiter))
	client.Create(factories.User, factories.Role(models.RoleKitchen))
	as := client.ActingAs(&owner)

	as.PostJSON("/api/v1/hr/employees/import-staff", nil).AssertOK().AssertJSONPath("data.created", float64(3))
	as.PostJSON("/api/v1/hr/employees/import-staff", nil).AssertOK().AssertJSONPath("data.created", float64(0))
	as.GetJSON("/api/v1/hr/employees").AssertOK().AssertJSONCount("data", 3)
}
