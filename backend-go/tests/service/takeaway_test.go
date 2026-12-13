package service_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
)

func TestTakeawayOnlyCafeCanOrderWithoutAnyTables(t *testing.T) {
	client := newClient(t)
	client.Create(factories.ServiceBusiness, func(business *models.BusinessProfile) { business.ServiceMode = models.Takeaway })
	item := newItem(client, "8.50")
	waiter := actingAs(client, models.RoleWaiter)

	client.AssertDatabaseCount("dining_tables", 0)
	waiter.GetJSON("/api/v1/service/catalog").AssertOK().
		AssertJSONPath("data.service_mode", "takeaway").
		AssertJSONCount("data.tables", 0).
		AssertJSONCount("data.areas", 0)

	order := waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type":  models.Takeaway,
		"pickup_name": "Amina",
		"items":       []map[string]any{{"menu_item_id": item.ID, "quantity": 2}},
	}).AssertCreated().
		AssertJSONPath("data.order_type", models.Takeaway).
		AssertJSONPath("data.table_label", nil).
		AssertJSONPath("data.dining_table_id", nil).
		AssertJSONPath("data.pickup_name", "Amina").
		AssertJSONPath("data.total", "17.00").
		JSON[resource[created]]().Data

	kitchen := actingAs(client, models.RoleKitchen)
	kitchen.GetJSON("/api/v1/orders").AssertOK().
		AssertJSONPath("data.0.id", order.ID).
		AssertJSONPath("data.0.pickup_name", "Amina")
	kitchen.PatchJSON(orderURL(order.ID, "/status"), map[string]any{"status": models.OrderPreparing}).
		AssertOK().AssertJSONPath("data.table_label", nil)
	kitchen.PatchJSON(orderURL(order.ID, "/status"), map[string]any{"status": models.OrderReady}).
		AssertOK().AssertJSONPath("data.order_type", models.Takeaway)
	waiter.PatchJSON(orderURL(order.ID, "/status"), map[string]any{"status": models.OrderServed}).
		AssertOK().AssertJSONPath("data.pickup_name", "Amina")
}

func TestBusinessModeAndOrderTypeAreEnforced(t *testing.T) {
	client := newClient(t)
	business := client.Create(factories.ServiceBusiness, func(business *models.BusinessProfile) { business.ServiceMode = models.Takeaway })
	table := newTable(client)
	item := newItem(client, "5.00")
	waiter := actingAs(client, models.RoleWaiter)
	lines := []map[string]any{{"menu_item_id": item.ID, "quantity": 1}}

	waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type": models.DineIn, "dining_table_id": table.ID, "items": lines,
	}).AssertUnprocessable().AssertInvalid("order_type").
		AssertJSONPath("errors.order_type.0", "This order type is disabled in business settings.")

	waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type": models.Takeaway, "dining_table_id": table.ID, "items": lines,
	}).AssertUnprocessable().AssertInvalid("dining_table_id")

	waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type": models.Takeaway, "items": lines,
	}).AssertCreated().AssertJSONPath("data.pickup_name", nil)

	update(t, client, &business, db.Values{"service_mode": models.DineIn})
	waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type": models.Takeaway, "items": lines,
	}).AssertUnprocessable().AssertInvalid("order_type")

	waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type": models.DineIn, "items": lines,
	}).AssertUnprocessable().AssertInvalid("dining_table_id")

	waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type": models.DineIn, "pickup_name": "Sam", "dining_table_id": table.ID, "items": lines,
	}).AssertUnprocessable().AssertInvalid("pickup_name")

	client.AssertDatabaseCount("orders", 1)
}
