package business_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// createStaff adds a teammate through the API, so their password is one the test knows.
func createStaff(t *testing.T, client *laraveltest.Client, owner *models.User, role string) models.User {
	t.Helper()
	client.ActingAs(owner).PostJSON("/api/v1/staff", map[string]any{
		"name": "Sam", "email": "sam@example.com", "role": role, "password": "twelve-char-password",
	}).AssertCreated()
	sam, err := model.Query[models.User]().WhereEq("email", "sam@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return sam
}

func TestStaffChangeTheirOwnPassword(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	sam := createStaff(t, client, &owner, models.RoleWaiter)
	as := client.ActingAs(&sam)

	as.PutJSON("/api/v1/auth/password", map[string]any{}).AssertUnprocessable().AssertInvalid("current_password", "password")
	as.PutJSON("/api/v1/auth/password", map[string]any{
		"current_password": "not-the-password", "password": "a-brand-new-password",
	}).AssertUnprocessable().AssertInvalid("current_password")
	as.PutJSON("/api/v1/auth/password", map[string]any{
		"current_password": "twelve-char-password", "password": "short",
	}).AssertUnprocessable().AssertInvalid("password")

	as.PutJSON("/api/v1/auth/password", map[string]any{
		"current_password": "twelve-char-password", "password": "a-brand-new-password",
	}).AssertNoContent()

	client.PostJSON("/api/v1/auth/login", map[string]string{"email": "sam@example.com", "password": "twelve-char-password"}).AssertUnprocessable()
	client.PostJSON("/api/v1/auth/login", map[string]string{"email": "sam@example.com", "password": "a-brand-new-password"}).AssertOK()
}

func TestGuestCannotChangeAPassword(t *testing.T) {
	client := tests.New(t)
	client.PutJSON("/api/v1/auth/password", map[string]any{"current_password": "x", "password": "twelve-char-password"}).AssertUnauthorized()
}

func TestOwnerResetsATeammatesPassword(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	sam := createStaff(t, client, &owner, models.RoleKitchen)
	as := client.ActingAs(&owner)

	as.PutJSON("/api/v1/staff/"+itoa(sam.ID)+"/password", map[string]any{}).AssertUnprocessable().AssertInvalid("password")
	as.PutJSON("/api/v1/staff/"+itoa(sam.ID)+"/password", map[string]any{"password": "short"}).AssertUnprocessable().AssertInvalid("password")
	as.PutJSON("/api/v1/staff/"+itoa(sam.ID)+"/password", map[string]any{"password": "reset-by-the-owner"}).AssertNoContent()

	client.PostJSON("/api/v1/auth/login", map[string]string{"email": "sam@example.com", "password": "twelve-char-password"}).AssertUnprocessable()
	client.PostJSON("/api/v1/auth/login", map[string]string{"email": "sam@example.com", "password": "reset-by-the-owner"}).AssertOK()

	as.PutJSON("/api/v1/staff/"+itoa(owner.ID)+"/password", map[string]any{"password": "reset-by-the-owner"}).AssertStatus(409)
	as.PutJSON("/api/v1/staff/9999/password", map[string]any{"password": "reset-by-the-owner"}).AssertNotFound()
}

func TestManagersCannotResetPasswords(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))

	client.ActingAs(&manager).PutJSON("/api/v1/staff/"+itoa(waiter.ID)+"/password", map[string]any{"password": "reset-by-a-manager"}).AssertForbidden()
}
