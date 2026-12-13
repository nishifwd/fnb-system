package service_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

func TestWaiterAndKitchenCanCompleteAnOrder(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	item := newItem(client, "12.50", func(item *models.MenuItem) { item.Name = "Flat White" })
	waiter := actingAs(client, models.RoleWaiter)
	kitchen := actingAs(client, models.RoleKitchen)

	client.GetJSON("/api/v1/orders").AssertUnauthorized()
	waiter.GetJSON("/api/v1/service/catalog").AssertOK().
		AssertJSONPath("data.tables.0.label", table.Label).
		AssertJSONPath("data.tables.0.area", "Unassigned").
		AssertJSONPath("data.tables.0.visit", nil).
		AssertJSONPath("data.tables.0.position_x", "30.00").
		AssertJSONPath("data.menu.0.name", "Flat White").
		AssertJSONPath("data.menu.0.price", "12.50").
		AssertJSONPath("data.layout.entrance_x", "50.00").
		AssertJSONPath("data.currency", "MYR").
		AssertJSONPath("data.service_mode", "both")

	order := waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type":      models.DineIn,
		"dining_table_id": table.ID,
		"note":            "No sugar",
		"items":           []map[string]any{{"menu_item_id": item.ID, "quantity": 2}},
	}).AssertCreated().
		AssertJSONPath("data.status", models.OrderPlaced).
		AssertJSONPath("data.total", "25.00").
		AssertJSONPath("data.table_label", table.Label).
		AssertJSONPath("data.source", "staff").
		AssertJSONPathWhere("data.created_by", func(id int64) bool { return id > 0 }).
		AssertJSONPathWhere("data.created_at", func(at string) bool { return len(at) == 25 && at[19:] == "+00:00" }).
		JSON[resource[created]]().Data

	update(t, client, &item, db.Values{"name": "New name", "price": numeric.MustParse("15.00")})
	kitchen.GetJSON("/api/v1/orders").AssertOK().
		AssertJSONPath("data.0.items.0.name", "Flat White").
		AssertJSONPath("data.0.items.0.unit_price", "12.50").
		AssertJSONPath("data.0.items.0.line_total", "25.00")

	status := orderURL(order.ID, "/status")
	waiter.PatchJSON(status, map[string]any{"status": models.OrderPreparing}).AssertForbidden()
	kitchen.PatchJSON(status, map[string]any{"status": models.OrderReady}).AssertConflict().
		AssertJSONPath("message", "The order status has changed. Refresh and try again.")
	kitchen.PatchJSON(status, map[string]any{"status": models.OrderPreparing}).AssertOK().
		AssertJSONPath("data.status", models.OrderPreparing).
		AssertJSONPath("data.items.0.status", models.OrderPreparing)
	kitchen.PatchJSON(status, map[string]any{"status": models.OrderReady}).AssertOK().
		AssertJSONPath("data.status", models.OrderReady)
	kitchen.PatchJSON(status, map[string]any{"status": models.OrderServed}).AssertForbidden()
	waiter.PatchJSON(status, map[string]any{"status": models.OrderServed}).AssertOK().
		AssertJSONPath("data.status", models.OrderServed)
	waiter.GetJSON("/api/v1/orders").AssertOK().AssertJSONCount("data", 0)
	waiter.PatchJSON(status, map[string]any{"status": "cooking"}).AssertUnprocessable().AssertInvalid("status")
	waiter.PatchJSON(orderURL(order.ID+1000, "/status"), map[string]any{"status": models.OrderServed}).AssertNotFound()
}

func TestUnavailableItemsAndInvalidQuantitiesAreRejected(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	item := newItem(client, "9.00")
	update(t, client, &item, db.Values{"is_available": false})
	waiter := actingAs(client, models.RoleWaiter)

	waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type":      models.DineIn,
		"dining_table_id": table.ID,
		"items":           []map[string]any{{"menu_item_id": item.ID, "quantity": 1}},
	}).AssertUnprocessable().AssertInvalid("items").
		AssertJSONPath("errors.items.0", "One or more menu items are unavailable.")

	waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type":      models.DineIn,
		"dining_table_id": table.ID,
		"items":           []map[string]any{{"menu_item_id": item.ID, "quantity": 0}},
	}).AssertUnprocessable().AssertInvalid("items.0.quantity")

	client.AssertDatabaseCount("orders", 0)
}

func TestFoodAndDrinksCanBePreparedIndependently(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	food := newItem(client, "10.00", func(item *models.MenuItem) { item.Name = "Noodles" })
	drink := newDrink(client, "4.00", &models.DrinkOptions{Sizes: []string{"standard"}})
	waiter := actingAs(client, models.RoleWaiter)
	kitchen := actingAs(client, models.RoleKitchen)

	order := waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type":      models.DineIn,
		"dining_table_id": table.ID,
		"items": []map[string]any{
			{"menu_item_id": food.ID, "quantity": 1},
			{"menu_item_id": drink.ID, "quantity": 1},
		},
	}).AssertCreated().
		AssertJSONPath("data.items.0.is_drink", false).
		AssertJSONPath("data.items.1.is_drink", true).
		JSON[resource[created]]().Data

	drinks := orderURL(order.ID, "/stations/drinks/status")
	foodStation := orderURL(order.ID, "/stations/food/status")
	waiter.PatchJSON(drinks, map[string]any{"status": models.OrderPreparing}).AssertForbidden()
	kitchen.PatchJSON(drinks, map[string]any{"status": models.OrderReady}).AssertConflict().
		AssertJSONPath("message", "This station has changed. Refresh and try again.")
	kitchen.PatchJSON(orderURL(order.ID, "/stations/bar/status"), map[string]any{"status": models.OrderPreparing}).AssertNotFound()
	kitchen.PatchJSON(drinks, map[string]any{"status": models.OrderPreparing}).AssertOK().
		AssertJSONPath("data.status", models.OrderPreparing).
		AssertJSONPath("data.items.0.status", models.OrderPlaced).
		AssertJSONPath("data.items.1.status", models.OrderPreparing)
	kitchen.PatchJSON(drinks, map[string]any{"status": models.OrderReady}).AssertOK().
		AssertJSONPath("data.status", models.OrderPreparing)
	waiter.PatchJSON(orderURL(order.ID, "/status"), map[string]any{"status": models.OrderServed}).AssertConflict()
	kitchen.PatchJSON(foodStation, map[string]any{"status": models.OrderPreparing}).AssertOK()
	kitchen.PatchJSON(foodStation, map[string]any{"status": models.OrderReady}).AssertOK().
		AssertJSONPath("data.status", models.OrderReady)
	waiter.PatchJSON(orderURL(order.ID, "/status"), map[string]any{"status": models.OrderServed}).AssertOK()
}

func TestKitchenCanTickItemsOffOneByOne(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	noodles := newItem(client, "10.00", func(item *models.MenuItem) { item.Name = "Noodles" })
	rice := newItem(client, "8.00", func(item *models.MenuItem) { item.Name = "Rice" })
	drink := newDrink(client, "4.00", &models.DrinkOptions{Sizes: []string{"standard"}})
	waiter := actingAs(client, models.RoleWaiter)
	kitchen := actingAs(client, models.RoleKitchen)

	order := waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type":      models.DineIn,
		"dining_table_id": table.ID,
		"items": []map[string]any{
			{"menu_item_id": noodles.ID, "quantity": 1},
			{"menu_item_id": rice.ID, "quantity": 1},
			{"menu_item_id": drink.ID, "quantity": 1},
		},
	}).AssertCreated().JSON[resource[struct {
		ID    int64 `json:"id"`
		Items []struct {
			ID int64 `json:"id"`
		} `json:"items"`
	}]]().Data

	first, third := order.Items[0].ID, order.Items[2].ID
	tick := func(id int64) string { return orderURL(order.ID, "/items/"+strconv.FormatInt(id, 10)+"/status") }

	kitchen.PatchJSON(tick(first), map[string]any{"status": models.OrderReady}).AssertConflict()
	kitchen.PatchJSON(orderURL(order.ID, "/stations/food/status"), map[string]any{"status": models.OrderPreparing}).AssertOK()
	waiter.PatchJSON(tick(first), map[string]any{"status": models.OrderReady}).AssertForbidden()
	kitchen.PatchJSON(tick(first), map[string]any{"status": "cooked"}).AssertUnprocessable()
	kitchen.PatchJSON(tick(first), map[string]any{"status": models.OrderServed}).AssertForbidden()
	kitchen.PatchJSON(tick(third), map[string]any{"status": models.OrderReady}).AssertConflict()
	kitchen.PatchJSON(tick(99999), map[string]any{"status": models.OrderReady}).AssertNotFound()

	kitchen.PatchJSON(tick(first), map[string]any{"status": models.OrderReady}).AssertOK().
		AssertJSONPath("data.items.0.status", models.OrderReady).
		AssertJSONPath("data.items.1.status", models.OrderPreparing).
		AssertJSONPath("data.status", models.OrderPreparing)
	kitchen.PatchJSON(tick(first), map[string]any{"status": models.OrderPreparing}).AssertOK().
		AssertJSONPath("data.items.0.status", models.OrderPreparing)
	kitchen.PatchJSON(tick(first), map[string]any{"status": models.OrderReady}).AssertOK()

	// Finishing the station still works when some lines were already ticked.
	kitchen.PatchJSON(orderURL(order.ID, "/stations/food/status"), map[string]any{"status": models.OrderReady}).AssertOK().
		AssertJSONPath("data.items.1.status", models.OrderReady).
		AssertJSONPath("data.status", models.OrderPreparing)
	kitchen.PatchJSON(orderURL(order.ID, "/stations/drinks/status"), map[string]any{"status": models.OrderPreparing}).AssertOK()
	kitchen.PatchJSON(tick(third), map[string]any{"status": models.OrderReady}).AssertOK().
		AssertJSONPath("data.status", models.OrderReady)

	waiter.PatchJSON(orderURL(order.ID, "/status"), map[string]any{"status": models.OrderServed}).AssertOK()
	kitchen.PatchJSON(tick(first), map[string]any{"status": models.OrderPreparing}).AssertConflict()
}

func TestKitchenCannotPlaceOrders(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	item := newItem(client, "5.00")

	actingAs(client, models.RoleKitchen).PostJSON("/api/v1/orders", map[string]any{
		"order_type":      models.DineIn,
		"dining_table_id": table.ID,
		"items":           []map[string]any{{"menu_item_id": item.ID, "quantity": 1}},
	}).AssertForbidden()
}

func TestServedOrdersLeaveTheKitchenBoardAndBillingRolesAreEnforced(t *testing.T) {
	client := newClient(t)
	client.Create(factories.ServiceBusiness)
	order := newOrder(client, "5.00", func(order *models.Order) { order.Status = models.OrderServed })
	waiter := actingAs(client, models.RoleWaiter)

	waiter.GetJSON("/api/v1/orders").AssertOK().AssertJSONCount("data", 0)
	waiter.GetJSON(billingURL(order.ID, "")).AssertOK().AssertJSONPath("data.order.status", models.OrderServed)
}

func TestWaiterCanServeItemsOneByOne(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	noodles := newItem(client, "10.00", func(item *models.MenuItem) { item.Name = "Noodles" })
	drink := newDrink(client, "4.00", &models.DrinkOptions{Sizes: []string{"standard"}})
	waiter := actingAs(client, models.RoleWaiter)
	kitchen := actingAs(client, models.RoleKitchen)

	order := waiter.PostJSON("/api/v1/orders", map[string]any{
		"order_type":      models.DineIn,
		"dining_table_id": table.ID,
		"items": []map[string]any{
			{"menu_item_id": noodles.ID, "quantity": 1},
			{"menu_item_id": drink.ID, "quantity": 1},
		},
	}).AssertCreated().JSON[resource[struct {
		ID    int64 `json:"id"`
		Items []struct {
			ID int64 `json:"id"`
		} `json:"items"`
	}]]().Data

	food, cold := order.Items[0].ID, order.Items[1].ID
	line := func(id int64) string { return orderURL(order.ID, "/items/"+strconv.FormatInt(id, 10)+"/status") }
	serve := map[string]any{"status": models.OrderServed}

	// A line that is not made yet cannot be served.
	waiter.PatchJSON(line(cold), serve).AssertConflict()
	kitchen.PatchJSON(orderURL(order.ID, "/stations/drinks/status"), map[string]any{"status": models.OrderPreparing}).AssertOK()
	kitchen.PatchJSON(orderURL(order.ID, "/stations/drinks/status"), map[string]any{"status": models.OrderReady}).AssertOK()
	kitchen.PatchJSON(orderURL(order.ID, "/stations/food/status"), map[string]any{"status": models.OrderPreparing}).AssertOK()

	// Only waiters serve; the drink goes out while the food is still cooking.
	kitchen.PatchJSON(line(cold), serve).AssertForbidden()
	waiter.PatchJSON(line(cold), serve).AssertOK().
		AssertJSONPath("data.items.1.status", models.OrderServed).
		AssertJSONPath("data.status", models.OrderPreparing)
	waiter.PatchJSON(line(food), serve).AssertConflict()

	// The kitchen cannot touch a served line, and finishing the food station keeps it served.
	kitchen.PatchJSON(line(cold), map[string]any{"status": models.OrderPreparing}).AssertConflict()
	kitchen.PatchJSON(orderURL(order.ID, "/stations/food/status"), map[string]any{"status": models.OrderReady}).AssertOK().
		AssertJSONPath("data.items.1.status", models.OrderServed).
		AssertJSONPath("data.status", models.OrderReady)

	// A mistaken tap can be undone by the waiter only.
	kitchen.PatchJSON(line(cold), map[string]any{"status": models.OrderReady}).AssertForbidden()
	waiter.PatchJSON(line(cold), map[string]any{"status": models.OrderReady}).AssertOK().
		AssertJSONPath("data.items.1.status", models.OrderReady)
	waiter.PatchJSON(line(cold), serve).AssertOK()

	// Serving the last line serves the order and frees the table once it is settled.
	waiter.PatchJSON(line(food), serve).AssertOK().AssertJSONPath("data.status", models.OrderServed)
	waiter.GetJSON("/api/v1/orders").AssertOK().AssertJSONCount("data", 0)
	waiter.PatchJSON(line(food), map[string]any{"status": models.OrderReady}).AssertConflict()
}
