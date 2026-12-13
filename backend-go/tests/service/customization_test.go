package service_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

func takeaway(items ...map[string]any) map[string]any {
	return map[string]any{"order_type": models.Takeaway, "items": items}
}

func TestSeparateDrinkVariantsAndFoodRemarksReachTheKitchen(t *testing.T) {
	client := newClient(t)
	drink := newDrink(client, "12.00", allOptions())
	update(t, client, &drink, db.Values{"name": "Latte"})
	food := newItem(client, "8.00", func(item *models.MenuItem) { item.Name = "Toast" })
	waiter := actingAs(client, models.RoleWaiter)
	kitchen := actingAs(client, models.RoleKitchen)

	waiter.GetJSON("/api/v1/service/catalog").AssertOK().
		AssertJSONPathWhere("data.menu", func(menu []struct {
			IsDrink bool `json:"is_drink"`
		}) bool {
			drinks := 0
			for _, entry := range menu {
				if entry.IsDrink {
					drinks++
				}
			}
			return len(menu) == 2 && drinks == 1
		})

	waiter.PostJSON("/api/v1/orders", takeaway(
		map[string]any{"menu_item_id": drink.ID, "quantity": 1, "temperature": "hot", "sugar": "less"},
		map[string]any{"menu_item_id": drink.ID, "quantity": 2, "temperature": "iced", "sugar": "more", "ice": "less", "size": "large"},
		map[string]any{"menu_item_id": food.ID, "quantity": 1, "remark": "No butter"},
	)).AssertCreated().
		AssertJSONPath("data.total", "44.00").
		AssertJSONPath("data.items.0.preparation.temperature", "hot").
		AssertJSONPath("data.items.0.preparation.ice", nil).
		AssertJSONPath("data.items.0.preparation.size", "standard").
		AssertJSONPath("data.items.1.preparation.ice", "less").
		AssertJSONPath("data.items.1.preparation.size", "large").
		AssertJSONPath("data.items.2.remark", "No butter").
		AssertJSONPath("data.items.2.preparation", nil)

	update(t, client, &drink, db.Values{"name": "New latte", "is_drink": false})
	kitchen.GetJSON("/api/v1/orders").AssertOK().
		AssertJSONPath("data.0.items.0.name", "Latte").
		AssertJSONPath("data.0.items.0.remark", nil).
		AssertJSONPath("data.0.items.0.is_drink", true).
		AssertJSONPath("data.0.items.1.preparation.sugar", "more").
		AssertJSONPath("data.0.items.2.preparation", nil)
}

func TestInvalidDrinkChoicesAreRejectedWithoutCreatingAnOrder(t *testing.T) {
	client := newClient(t)
	drink := newDrink(client, "5.00", allOptions())
	plainDrink := newDrink(client, "5.00", nil)
	food := newItem(client, "5.00")
	waiter := actingAs(client, models.RoleWaiter)

	cases := []struct {
		line  map[string]any
		field string
	}{
		{map[string]any{"menu_item_id": drink.ID, "quantity": 1}, "items.0.temperature"},
		{map[string]any{"menu_item_id": drink.ID, "quantity": 1, "temperature": "iced", "sugar": "standard"}, "items.0.ice"},
		{map[string]any{"menu_item_id": drink.ID, "quantity": 1, "temperature": "hot", "sugar": "standard", "ice": "normal"}, "items.0.ice"},
		{map[string]any{"menu_item_id": drink.ID, "quantity": 1, "temperature": "hot", "sugar": "standard", "size": "small"}, "items.0.size"},
		{map[string]any{"menu_item_id": drink.ID, "quantity": 1, "temperature": "hot", "sugar": "standard", "remark": "Oat milk"}, "items.0.remark"},
		{map[string]any{"menu_item_id": plainDrink.ID, "quantity": 1, "sugar": "less"}, "items.0.sugar"},
		{map[string]any{"menu_item_id": food.ID, "quantity": 1, "temperature": "hot"}, "items.0"},
		{map[string]any{"menu_item_id": food.ID, "quantity": 1, "remark": strings.Repeat("a", 501)}, "items.0.remark"},
		{map[string]any{"menu_item_id": food.ID, "quantity": 21}, "items.0.quantity"},
		{map[string]any{"menu_item_id": drink.ID, "quantity": 1, "temperature": "warm"}, "items.0.temperature"},
	}
	for _, tc := range cases {
		waiter.PostJSON("/api/v1/orders", takeaway(tc.line)).AssertUnprocessable().AssertInvalid(tc.field)
	}

	client.AssertDatabaseCount("orders", 0)
}

func TestUnconfiguredDrinkUsesStandardSizeWithoutExtraChoices(t *testing.T) {
	client := newClient(t)
	drink := newDrink(client, "5.00", nil)

	actingAs(client, models.RoleWaiter).PostJSON("/api/v1/orders", takeaway(
		map[string]any{"menu_item_id": drink.ID, "quantity": 1},
	)).AssertCreated().
		AssertJSONPath("data.items.0.preparation.size", "standard").
		AssertJSONPath("data.items.0.preparation.sugar", nil).
		AssertJSONPath("data.items.0.preparation.ice", nil)
}

func TestExistingDrinkOrdersWithoutSizeDisplayAsStandard(t *testing.T) {
	client := newClient(t)
	order := newOrder(client, "12.00")
	stored := models.Preparation{Temperature: new("iced"), Sugar: new("less"), Ice: new("normal")}
	client.Create(factories.ServiceOrderItem, func(item *models.OrderItem) {
		item.OrderID = order.ID
		item.UnitPrice = numeric.MustParse("12.00")
		item.Preparation = new(db.NewJSON(stored))
	})
	if _, err := db.Table("order_items").WhereEq("order_id", order.ID).Update(client.Context(), db.Values{
		"preparation": `{"temperature":"iced","sugar":"less","ice":"normal"}`,
	}); err != nil {
		t.Fatal(err)
	}

	actingAs(client, models.RoleKitchen).GetJSON("/api/v1/orders").AssertOK().
		AssertJSONPath("data.0.items.0.preparation.size", "standard").
		AssertJSONPath("data.0.items.0.preparation.sugar", "less")
}
