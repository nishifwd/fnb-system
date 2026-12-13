package service_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/ordering"
)

func customerBase(table models.DiningTable) string {
	return "/api/v1/customer/tables/" + *table.QRToken
}

func seat(t *testing.T, client *laraveltest.Client, table models.DiningTable) models.TableVisit {
	t.Helper()

	visit, err := ordering.OpenVisit(client.Context(), table.ID)
	if err != nil {
		t.Fatal(err)
	}

	return visit
}

func TestGuestOrderUsesTableTokenAndReachesTheKitchenOnce(t *testing.T) {
	client := newClient(t)
	client.Create(factories.ServiceBusiness, func(business *models.BusinessProfile) { business.Name = "Kopi Corner" })
	table := client.Create(factories.ServiceTable, func(table *models.DiningTable) { table.Label = "T7" })
	otherTable := newTable(client)
	seat(t, client, table)
	drink := newDrink(client, "12.00", allOptions())
	food := newItem(client, "8.00")
	base := customerBase(table)
	key := orderKey()

	client.GetJSON(base+"/catalog").AssertOK().
		AssertJSONPath("data.business_name", "Kopi Corner").
		AssertJSONPath("data.table.label", "T7").
		AssertJSONPath("data.table.visit_open", true).
		AssertJSONPath("data.currency", "MYR").
		AssertJSONCount("data.menu", 2)

	payload := map[string]any{
		"order_key":       key,
		"expected_total":  "28.00",
		"dining_table_id": otherTable.ID,
		"note":            "Please bring napkins",
		"items": []map[string]any{
			{"menu_item_id": drink.ID, "quantity": 1, "temperature": "iced", "sugar": "less", "ice": "normal", "size": "large"},
			{"menu_item_id": food.ID, "quantity": 2, "remark": "No butter"},
		},
	}
	order := client.PostJSON(base+"/orders", payload).AssertCreated().
		AssertJSONPath("data.total", "28.00").
		AssertJSONPath("data.status", models.OrderPlaced).
		AssertJSONPath("data.currency", "MYR").
		JSON[resource[created]]().Data
	client.PostJSON(base+"/orders", payload).AssertOK().AssertJSONPath("data.id", order.ID)
	client.AssertDatabaseCount("orders", 1)
	client.AssertDatabaseHas("orders", db.Values{
		"id": order.ID, "dining_table_id": table.ID, "created_by": nil, "source": "customer_qr", "public_order_key": key,
	})
	client.GetJSON(base+"/orders/"+key).AssertOK().AssertJSONPath("data.status", models.OrderPlaced)
	client.GetJSON(customerBase(otherTable) + "/orders/" + key).AssertNotFound()

	actingAs(client, models.RoleKitchen).GetJSON("/api/v1/orders").AssertOK().
		AssertJSONPath("data.0.source", "customer_qr").
		AssertJSONPath("data.0.items.0.preparation.size", "large").
		AssertJSONPath("data.0.items.1.remark", "No butter").
		AssertJSONPath("data.0.note", "Please bring napkins")
}

func TestReusedOrderKeyForAnotherTableIsRejected(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	otherTable := newTable(client)
	seat(t, client, table)
	seat(t, client, otherTable)
	item := newItem(client, "8.00")
	key := orderKey()
	payload := map[string]any{
		"order_key": key, "expected_total": "8.00", "items": []map[string]any{{"menu_item_id": item.ID, "quantity": 1}},
	}

	client.PostJSON(customerBase(table)+"/orders", payload).AssertCreated()
	client.PostJSON(customerBase(otherTable)+"/orders", payload).AssertUnprocessable().AssertInvalid("order_key")
	client.AssertDatabaseCount("orders", 1)
}

func TestQrAccessFollowsTheTableToken(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	oldToken := *table.QRToken

	client.GetJSON("/api/v1/customer/tables/invalid/catalog").AssertNotFound()
	client.GetJSON(customerBase(table) + "/catalog").AssertOK()

	update(t, client, &table, db.Values{"qr_enabled": false})
	client.GetJSON("/api/v1/customer/tables/" + oldToken + "/catalog").AssertNotFound()

	newToken := str.Random(models.QRTokenLength)
	update(t, client, &table, db.Values{"qr_enabled": true, "qr_token": newToken})
	client.GetJSON("/api/v1/customer/tables/" + oldToken + "/catalog").AssertNotFound()
	client.GetJSON("/api/v1/customer/tables/" + newToken + "/catalog").AssertOK()
}

func TestCustomerOrderRespectsServiceModeAndMenuValidation(t *testing.T) {
	client := newClient(t)
	business := client.Create(factories.ServiceBusiness)
	table := newTable(client)
	seat(t, client, table)
	food := newItem(client, "8.00")
	base := customerBase(table)
	key := orderKey()

	client.PostJSON(base+"/orders", map[string]any{
		"order_key":       key,
		"expected_total":  "8.00",
		"dining_table_id": 999,
		"items":           []map[string]any{{"menu_item_id": food.ID, "quantity": 1, "temperature": "hot"}},
	}).AssertUnprocessable().AssertInvalid("items.0")

	update(t, client, &food, db.Values{"is_available": false})
	unavailable := map[string]any{
		"order_key": key, "expected_total": "8.00", "items": []map[string]any{{"menu_item_id": food.ID, "quantity": 1}},
	}
	client.PostJSON(base+"/orders", unavailable).AssertUnprocessable().AssertInvalid("items")
	client.AssertDatabaseCount("orders", 0)

	update(t, client, &business, db.Values{"service_mode": models.Takeaway})
	client.GetJSON(base + "/catalog").AssertNotFound()
	client.PostJSON(base+"/orders", unavailable).AssertNotFound()
}

func TestCustomerOrderRequiresASeatedTableAndValidInput(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	food := newItem(client, "8.00")
	base := customerBase(table) + "/orders"
	lines := []map[string]any{{"menu_item_id": food.ID, "quantity": 1}}

	client.PostJSON(base, map[string]any{"order_key": orderKey(), "expected_total": "8.00", "items": lines}).
		AssertUnprocessable().AssertInvalid("table")

	seat(t, client, table)
	client.PostJSON(base, map[string]any{"order_key": "not-a-uuid", "expected_total": "8.00", "items": lines}).
		AssertUnprocessable().AssertInvalid("order_key")
	client.PostJSON(base, map[string]any{"order_key": orderKey(), "expected_total": "8.005", "items": lines}).
		AssertUnprocessable().AssertInvalid("expected_total")
	client.PostJSON(base, map[string]any{"order_key": orderKey(), "expected_total": "8.00"}).
		AssertUnprocessable().AssertInvalid("items")
	client.AssertDatabaseCount("orders", 0)
}

func TestCustomerMustConfirmUpdatedMenuSubtotal(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	food := newItem(client, "8.00")
	seat(t, client, table)
	base := customerBase(table) + "/orders"
	payload := map[string]any{
		"order_key": orderKey(), "expected_total": "8.00", "items": []map[string]any{{"menu_item_id": food.ID, "quantity": 1}},
	}

	update(t, client, &food, db.Values{"price": "9.00"})
	client.PostJSON(base, payload).AssertUnprocessable().AssertInvalid("expected_total")
	client.AssertDatabaseCount("orders", 0)

	payload["expected_total"] = "9.00"
	client.PostJSON(base, payload).AssertCreated().AssertJSONPath("data.total", "9.00")
}

func TestCatalogReadsDoNotUseTheOrderSubmissionLimit(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	food := newItem(client, "8.00")
	seat(t, client, table)
	base := customerBase(table)

	for range 10 {
		client.GetJSON(base + "/catalog").AssertOK()
	}

	client.PostJSON(base+"/orders", map[string]any{
		"order_key": orderKey(), "expected_total": "8.00", "items": []map[string]any{{"menu_item_id": food.ID, "quantity": 1}},
	}).AssertCreated()
}

func TestCustomerOrderSubmissionsAreRateLimited(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	food := newItem(client, "8.00")
	seat(t, client, table)

	var statuses []int
	for range 11 {
		statuses = append(statuses, client.PostJSON(customerBase(table)+"/orders", map[string]any{
			"order_key": orderKey(), "expected_total": "8.00", "items": []map[string]any{{"menu_item_id": food.ID, "quantity": 1}},
		}).Status)
	}

	if got := statuses[len(statuses)-1]; got != 429 {
		t.Errorf("the eleventh order returned %d, want 429 (statuses %v)", got, fmt.Sprint(statuses))
	}
}

func TestGuestSeesAReceiptOnlyAfterStaffRecordPayment(t *testing.T) {
	client := newClient(t)
	client.Create(factories.ServiceBusiness, func(business *models.BusinessProfile) { business.Name = "Kopi Corner" })
	table := newTable(client)
	otherTable := newTable(client)
	seat(t, client, table)
	food := newItem(client, "8.00")
	base := customerBase(table)
	key := orderKey()

	order := client.PostJSON(base+"/orders", map[string]any{
		"order_key": key, "expected_total": "16.00",
		"items": []map[string]any{{"menu_item_id": food.ID, "quantity": 2, "remark": "No butter"}},
	}).AssertCreated().JSON[resource[created]]().Data

	client.GetJSON(base + "/orders/" + key).AssertOK().AssertJSONMissingPath("data.receipt")

	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	staff := client.ActingAs(&waiter)
	staff.PatchJSON(orderURL(order.ID, "/status"), map[string]any{"status": models.OrderServed})
	staff.PostJSON(billingURL(order.ID, "/payment"), map[string]any{
		"payment_method": "cash", "discount_amount": "0", "expected_grand_total": "16.00",
	}).AssertOK()

	client.GetJSON(base+"/orders/"+key).AssertOK().
		AssertJSONPath("data.receipt.bill.number", fmt.Sprintf("R-%06d", order.ID)).
		AssertJSONPath("data.receipt.bill.business.name", "Kopi Corner").
		AssertJSONPath("data.receipt.bill.payment_method", "cash").
		AssertJSONPath("data.receipt.items.0.name", food.Name).
		AssertJSONPath("data.receipt.items.0.quantity", 2).
		AssertJSONPath("data.receipt.items.0.remark", "No butter").
		AssertJSONMissingPath("data.receipt.bill.payment_verified_by")
	// The receipt is only for the guest who holds both the table token and the order key.
	client.GetJSON(customerBase(otherTable) + "/orders/" + key).AssertNotFound()
}
