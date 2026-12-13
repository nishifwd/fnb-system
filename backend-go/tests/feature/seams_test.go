package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func staffClient(t *testing.T, role string) (*laraveltest.Client, *laraveltest.Client) {
	t.Helper()

	client := tests.New(t)
	user := client.Create(factories.User, factories.Role(role))

	return client, client.ActingAs(&user).WithHeader("Accept", "application/json")
}

func TestQRCanBeDisabledAndRotatedAndTheCustomerCatalogFollows(t *testing.T) {
	client, manager := staffClient(t, models.RoleManager)
	client.Create(factories.BusinessProfile)
	area := client.Create(factories.FloorArea)
	table := client.Create(factories.DiningTable, factories.InArea(area))
	oldToken := *table.QRToken

	client.GetJSON("/api/v1/customer/tables/invalid/catalog").AssertNotFound()
	manager.PatchJSON("/api/v1/tables/"+itoa(table.ID)+"/qr", map[string]any{"qr_enabled": false}).
		AssertOK().AssertJSONPath("data.qr_enabled", false)
	client.GetJSON("/api/v1/customer/tables/" + oldToken + "/catalog").AssertNotFound()

	manager.PatchJSON("/api/v1/tables/"+itoa(table.ID)+"/qr", map[string]any{"qr_enabled": true}).AssertOK()
	rotated := manager.PostJSON("/api/v1/tables/"+itoa(table.ID)+"/qr/rotate", nil).AssertOK().
		JSON[struct {
		Data struct {
			Token string `json:"qr_token"`
		} `json:"data"`
	}]().Data.Token
	if rotated == oldToken {
		t.Fatal("rotating the QR kept the old token")
	}
	client.GetJSON("/api/v1/customer/tables/" + oldToken + "/catalog").AssertNotFound()
	client.GetJSON("/api/v1/customer/tables/" + rotated + "/catalog").AssertOK()

	_, waiter := staffClient(t, models.RoleWaiter)
	waiter.PostJSON("/api/v1/tables/1/qr/rotate", nil).AssertForbidden()
}

func TestSwitchingServiceModeToTakeawayHidesTheTableCatalog(t *testing.T) {
	client, owner := staffClient(t, models.RoleOwner)
	profile := client.Create(factories.BusinessProfile)
	area := client.Create(factories.FloorArea)
	table := client.Create(factories.DiningTable, factories.InArea(area))
	catalog := "/api/v1/customer/tables/" + *table.QRToken + "/catalog"

	client.GetJSON(catalog).AssertOK()
	owner.PutJSON("/api/v1/business", map[string]any{"name": profile.Name, "currency": "MYR", "service_mode": "takeaway"}).
		AssertOK().AssertJSONPath("data.service_mode", "takeaway")
	client.GetJSON(catalog).AssertNotFound()
	owner.GetJSON("/api/v1/service/catalog").AssertOK().AssertJSONPath("data.service_mode", "takeaway")
}

func TestOnlyManagersCanEditTheMenuAndTables(t *testing.T) {
	client, waiter := staffClient(t, models.RoleWaiter)
	category := client.Create(factories.MenuCategory)
	item := client.Create(factories.MenuItem, factories.InCategory(category))

	waiter.PutJSON("/api/v1/items/"+itoa(item.ID), map[string]any{"name": "Nope"}).AssertForbidden()

	_, kitchen := staffClient(t, models.RoleKitchen)
	kitchen.GetJSON("/api/v1/tables").AssertForbidden()
	client.GetJSON("/api/v1/tables").AssertUnauthorized()
}

func TestOpeningHoursHalalStatusAndTimezoneAreValidated(t *testing.T) {
	_, owner := staffClient(t, models.RoleOwner)
	base := func(extra map[string]any) map[string]any {
		body := map[string]any{"name": "Cafe", "currency": "MYR", "service_mode": "both"}
		for key, value := range extra {
			body[key] = value
		}

		return body
	}

	owner.PutJSON("/api/v1/business", base(map[string]any{
		"timezone": "Asia/Kuala_Lumpur",
		"opening_hours": map[string]any{
			"mon": map[string]any{"closed": true},
			"tue": map[string]any{"closed": false, "open": "08:00", "close": "18:00"},
		},
		"halal_status": "certified",
		"halal_note":   "JAKIM certificate on display.",
		"about":        "Neighbourhood cafe",
	})).AssertStatus(201).
		AssertJSONPath("data.halal_status", "certified").
		AssertJSONPath("data.opening_hours.tue.open", "08:00").
		AssertJSONPath("data.opening_hours.mon.closed", true).
		AssertJSONPath("data.opening_hours.sun.closed", true)

	owner.PutJSON("/api/v1/business", base(map[string]any{
		"opening_hours": map[string]any{"tue": map[string]any{"closed": false, "open": "18:00", "close": "09:00"}},
	})).AssertUnprocessable().
		AssertInvalid("opening_hours.tue").
		AssertSee("Enter an opening time before the closing time, or mark the day as closed.")

	owner.PutJSON("/api/v1/business", base(map[string]any{
		"opening_hours": map[string]any{"funday": map[string]any{"closed": true}},
		"halal_status":  "maybe",
		"timezone":      "Mars/Base",
	})).AssertUnprocessable().AssertInvalid("opening_hours", "halal_status", "timezone")

	owner.GetJSON("/api/v1/business").AssertOK().AssertJSONPath("data.halal_status", "certified")
}

func TestPaymentQRAndMenuImagesReachTheirConsumers(t *testing.T) {
	client, owner := staffClient(t, models.RoleOwner)
	client.Create(factories.BusinessProfile)
	area := client.Create(factories.FloorArea)
	table := client.Create(factories.DiningTable, factories.InArea(area))
	category := client.Create(factories.MenuCategory)
	item := client.Create(factories.MenuItem, factories.InCategory(category))

	owner.Upload("/api/v1/business/payment-qr", nil, webtest.FakeImage("qr", "qr.png", 40, 40)).AssertOK().
		AssertJSONPath("data.has_payment_qr", true)
	owner.Get("/api/v1/business/payment-qr").AssertOK()
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	client.ActingAs(&waiter).Get("/api/v1/business/payment-qr").AssertOK()
	kitchen := client.Create(factories.User, factories.Role(models.RoleKitchen))
	client.ActingAs(&kitchen).Get("/api/v1/business/payment-qr").AssertForbidden()

	owner.Upload("/api/v1/items/"+itoa(item.ID)+"/image", nil, webtest.FakeImage("image", "item.png", 40, 40)).AssertOK()
	client.GetJSON("/api/v1/customer/tables/"+*table.QRToken+"/catalog").AssertOK().
		AssertJSONPathWhere("data.menu.0.image_url", func(url string) bool { return url != "" })

	owner.DeleteJSON("/api/v1/business/payment-qr", nil).AssertNoContent()
	owner.Get("/api/v1/business/payment-qr").AssertNotFound()
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
