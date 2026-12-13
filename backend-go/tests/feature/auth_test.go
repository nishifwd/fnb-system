package feature_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestHealth(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/health").AssertOK().AssertExactJSON(map[string]string{"status": "ok", "service": "fnb-system"})
}

func TestStaffCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, factories.Role(models.RoleWaiter))

	client.GetJSON("/api/v1/auth/me").AssertUnauthorized()

	client.PostJSON("/api/v1/auth/login", map[string]string{"email": user.Email, "password": "password"}).
		AssertOK().
		AssertJSONPath("data.user.role", "waiter").
		AssertJSONPath("data.user.email", user.Email).
		AssertJSONMissingPath("data.user.password").
		AssertJSONPathWhere("data.csrf_token", func(token string) bool { return token != "" })

	client.GetJSON("/api/v1/auth/me").AssertOK().AssertJSONPath("data.id", user.ID)

	client.PostJSON("/api/v1/auth/logout", nil).AssertOK()
	client.GetJSON("/api/v1/auth/me").AssertUnauthorized()
}

func TestWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/v1/auth/login", map[string]string{"email": user.Email, "password": "nope"}).
		AssertUnprocessable().
		AssertJSONPath("errors.email.0", "The email or password is incorrect.")
}

func TestCSRFTokenIsIssued(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/auth/csrf").AssertOK().
		AssertJSONPathWhere("data.token", func(token string) bool { return len(token) > 10 })
}

func TestPasswordsHashedByPHPStillWork(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(user *models.User) {
		user.Password = "$2y$12$K4c9leQZKTA0HZ8FwvJ17ulcWSwRQ0PoYwtIXjkmUAnpaGDC4Jcce"
	})

	client.PostJSON("/api/v1/auth/login", map[string]string{"email": user.Email, "password": "correct-horse-battery"}).AssertOK()
}
