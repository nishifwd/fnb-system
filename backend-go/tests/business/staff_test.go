package business_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestCannotOpenManagementRoutesButHealthIsPublic(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/health").AssertOK()
	client.GetJSON("/api/v1/business").AssertUnauthorized()
	client.PostJSON("/api/v1/categories", map[string]any{}).AssertUnauthorized()
	client.GetJSON("/api/v1/staff").AssertUnauthorized()
}

func TestStaffRolesHaveLimitedAccess(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	kitchen := client.Create(factories.User, factories.Role(models.RoleKitchen))

	client.ActingAs(&manager).GetJSON("/api/v1/business").AssertOK()
	client.ActingAs(&manager).GetJSON("/api/v1/staff").AssertForbidden()
	client.ActingAs(&waiter).GetJSON("/api/v1/business").AssertForbidden()
	client.ActingAs(&kitchen).GetJSON("/api/v1/business").AssertForbidden()
	client.ActingAs(&kitchen).GetJSON("/api/v1/auth/me").AssertOK()
}

func TestOwnerCanCreateAndRemoveStaffButCannotCreateAnotherOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	as := client.ActingAs(&owner)

	type createdStaff struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	created := as.PostJSON("/api/v1/staff", map[string]any{
		"name": "Sam", "email": "sam@example.com", "role": models.RoleWaiter, "password": "twelve-char-password",
	}).AssertCreated().
		AssertJSONPath("data.role", "waiter").
		AssertJSONPath("data.name", "Sam").
		AssertJSONPath("data.email", "sam@example.com").
		AssertJSONMissingPath("data.password").
		JSON[createdStaff]()

	client.PostJSON("/api/v1/auth/login", map[string]string{"email": "sam@example.com", "password": "twelve-char-password"}).AssertOK()

	as.PostJSON("/api/v1/staff", map[string]any{
		"name": "Another Owner", "email": "owner2@example.com", "role": models.RoleOwner, "password": "twelve-char-password",
	}).AssertUnprocessable().AssertInvalid("role")

	as.GetJSON("/api/v1/staff").AssertOK().
		AssertJSONCount("data", 2).
		AssertJSONMissingPath("data.0.password").
		AssertJSONPath("data.1.name", "Sam")

	as.DeleteJSON("/api/v1/staff/"+itoa(owner.ID), nil).AssertStatus(409)
	as.DeleteJSON("/api/v1/staff/"+itoa(created.Data.ID), nil).AssertNoContent()
	client.AssertDatabaseMissing("users", db.Values{"id": created.Data.ID})
	as.DeleteJSON("/api/v1/staff/"+itoa(created.Data.ID), nil).AssertNotFound()
}

func TestNewStaffAreValidated(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	as := client.ActingAs(&owner)

	as.PostJSON("/api/v1/staff", map[string]any{}).AssertUnprocessable().AssertInvalid("name", "email", "role", "password")
	as.PostJSON("/api/v1/staff", map[string]any{
		"name": "Sam", "email": "sam@example.com", "role": models.RoleKitchen, "password": "short",
	}).AssertUnprocessable().AssertInvalid("password")
	as.PostJSON("/api/v1/staff", map[string]any{
		"name": "Sam", "email": owner.Email, "role": models.RoleKitchen, "password": "twelve-char-password",
	}).AssertUnprocessable().AssertInvalid("email")
}

func TestOwnerCanEditStaffNameEmailAndRole(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	sam := client.Create(factories.User, factories.Role(models.RoleWaiter))
	lee := client.Create(factories.User, factories.Role(models.RoleKitchen))
	as := client.ActingAs(&owner)
	url := "/api/v1/staff/" + itoa(sam.ID)

	as.PutJSON(url, map[string]any{"name": "Samantha", "email": "samantha@example.com", "role": models.RoleManager}).AssertOK().
		AssertJSONPath("data.name", "Samantha").
		AssertJSONPath("data.role", models.RoleManager).
		AssertJSONMissingPath("data.password")
	client.AssertDatabaseHas("users", db.Values{"id": sam.ID, "email": "samantha@example.com", "role": models.RoleManager})

	// Keeping the same email is fine; taking someone else's, an invalid role, or making another owner is not.
	as.PutJSON(url, map[string]any{"name": "Samantha", "email": "samantha@example.com", "role": models.RoleWaiter}).AssertOK()
	as.PutJSON(url, map[string]any{"name": "Samantha", "email": lee.Email, "role": models.RoleWaiter}).AssertUnprocessable().AssertInvalid("email")
	as.PutJSON(url, map[string]any{"name": "Samantha", "email": "samantha@example.com", "role": models.RoleOwner}).AssertUnprocessable().AssertInvalid("role")
	as.PutJSON(url, map[string]any{}).AssertUnprocessable().AssertInvalid("name", "email", "role")
	as.PutJSON("/api/v1/staff/999999", map[string]any{"name": "x", "email": "x@example.com", "role": models.RoleWaiter}).AssertNotFound()

	// The owner can rename themselves but never demote themselves.
	as.PutJSON("/api/v1/staff/"+itoa(owner.ID), map[string]any{"name": "Boss", "email": owner.Email, "role": models.RoleWaiter}).AssertOK().
		AssertJSONPath("data.name", "Boss").
		AssertJSONPath("data.role", models.RoleOwner)

	client.ActingAs(&sam).PutJSON("/api/v1/staff/"+itoa(lee.ID), map[string]any{"name": "x", "email": "x@example.com", "role": models.RoleOwner}).AssertForbidden()
}

func TestOwnerCannotRemoveTheirOwnAccountOrAnotherOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&owner).DeleteJSON("/api/v1/staff/"+itoa(other.ID), nil).AssertStatus(409).
		AssertJSONPath("message", "The owner account cannot be removed.")
}

func TestManagersCannotManageStaff(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	as := client.ActingAs(&manager)

	as.PostJSON("/api/v1/staff", map[string]any{
		"name": "Sam", "email": "sam@example.com", "role": models.RoleKitchen, "password": "twelve-char-password",
	}).AssertForbidden()
	as.DeleteJSON("/api/v1/staff/"+itoa(waiter.ID), nil).AssertForbidden()
}

func TestOwnerCreationCommandRefusesASecondOwner(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)

	client.Command("staff:create-owner").AssertFailed().AssertErrorOutputContains("An owner account already exists.")
}

func TestOwnerCreationCommandCreatesFirstOwner(t *testing.T) {
	client := tests.New(t)

	client.Command("staff:create-owner",
		laraveltest.Answer("Name", "Amina"),
		laraveltest.Answer("Email", "amina@example.com"),
		laraveltest.Answer("Password (at least 12 characters)", "private-password-123"),
	).AssertSuccessful().AssertErrorOutputContains("Owner account created.")

	client.AssertDatabaseHas("users", db.Values{"name": "Amina", "email": "amina@example.com", "role": models.RoleOwner})

	owner, err := model.Query[models.User]().WhereEq("email", "amina@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if owner.Password == "private-password-123" {
		t.Error("the owner's password was stored unhashed")
	}
	client.PostJSON("/api/v1/auth/login", map[string]string{"email": "amina@example.com", "password": "private-password-123"}).AssertOK()
}

func TestOwnerCreationCommandRejectsAShortPassword(t *testing.T) {
	client := tests.New(t)

	client.Command("staff:create-owner",
		laraveltest.Answer("Name", "Amina"),
		laraveltest.Answer("Email", "amina@example.com"),
		laraveltest.Answer("Password (at least 12 characters)", "short"),
	).AssertFailed().AssertErrorOutputContains("password")

	client.AssertDatabaseMissing("users", db.Values{"email": "amina@example.com"})
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }
