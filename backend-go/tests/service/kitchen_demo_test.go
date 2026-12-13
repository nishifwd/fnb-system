package service_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
	"app/models"
)

func TestKitchenDemoSeederCreatesOneOpenTableOrder(t *testing.T) {
	client := newClient(t)
	client.Create(factories.User)
	ctx := client.Context()

	for range 2 {
		if err := seeders.KitchenDemo.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}

	client.AssertDatabaseCount("orders", 1)
	client.AssertDatabaseCount("order_items", 5)
	client.AssertDatabaseCount("table_visits", 1)
	table, err := model.Query[models.DiningTable]().WhereEq("label", "DEMO").First(ctx)
	if err != nil || table.ActiveVisitID == nil || table.QRToken == nil {
		t.Fatalf("the DEMO table should be seated with a QR token: %+v, %v", table, err)
	}

	actingAs(client, models.RoleKitchen).GetJSON("/api/v1/orders").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.table_label", "DEMO").
		AssertJSONPath("data.0.total", "47.00").
		AssertJSONCount("data.0.items", 5).
		AssertJSONPath("data.0.items.0.name", "Sirap Bandung").
		AssertJSONPath("data.0.items.0.preparation.size", "large").
		AssertJSONPath("data.0.items.0.is_drink", true).
		AssertJSONPath("data.0.items.3.remark", "Without sambal").
		AssertJSONPath("data.0.items.3.preparation", nil)

	client.AssertDatabaseHas("orders", db.Values{"note": "Demo order: food and drinks from the same table", "source": "staff"})
}

func TestStaffCatalogListsOnlyOrderableItemsAndTheFloor(t *testing.T) {
	client := newClient(t)
	area := client.Create(factories.ServiceArea)
	table := client.Create(factories.ServiceTable, func(table *models.DiningTable) {
		table.Label = "A1"
		table.FloorAreaID = &area.ID
	})
	visit := seat(t, client, table)
	visible := newItem(client, "5.00", func(item *models.MenuItem) {
		item.Name = "Visible"
		item.ImagePath = new("menu-images/a.png")
	})
	hidden := newItem(client, "5.00")
	update(t, client, &hidden, db.Values{"is_available": false})
	inactive := client.Create(factories.ServiceCategory)
	update(t, client, &inactive, db.Values{"is_active": false})
	client.Create(factories.ServiceMenuItem, func(item *models.MenuItem) { item.MenuCategoryID = inactive.ID })

	actingAs(client, models.RoleWaiter).GetJSON("/api/v1/service/catalog").AssertOK().
		AssertJSONCount("data.menu", 1).
		AssertJSONPath("data.menu.0.id", visible.ID).
		AssertJSONPathWhere("data.menu.0.image_url", func(url string) bool {
			return len(url) > len("/api/v1/items/1/image?v=") && url[:len("/api/v1/items/")] == "/api/v1/items/"
		}).
		AssertJSONPath("data.menu.0.drink_options", nil).
		AssertJSONPath("data.tables.0.area", area.Name).
		AssertJSONPath("data.tables.0.floor_area_id", area.ID).
		AssertJSONPath("data.tables.0.visit.id", visit.ID).
		AssertJSONPath("data.areas.0.name", area.Name).
		AssertJSONPath("data.areas.0.width", "50.00").
		AssertJSONPath("data.layout.entrance_y", "100.00")
}
