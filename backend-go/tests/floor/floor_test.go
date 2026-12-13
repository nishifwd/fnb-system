package floor_test

import (
	"fmt"
	"regexp"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var tokenPattern = regexp.MustCompile(`^[A-Za-z0-9]{64}$`)

func ownerClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	owner := client.Create(factories.User)

	return client.ActingAs(&owner)
}

func indoor(client *laraveltest.Client) models.FloorArea {
	return client.Create(factories.FloorArea, func(area *models.FloorArea) {
		area.Name = "Indoor"
		factories.Bounds(0, 0, 100, 100)(area)
	})
}

func fetch[T any](t *testing.T, client *laraveltest.Client, id int64) T {
	t.Helper()

	found, err := model.Find[T](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return found
}

func TestTablesCanBeArrangedAndValidated(t *testing.T) {
	client := ownerClient(t)
	inside := indoor(client)

	client.GetJSON("/api/v1/areas").AssertOK().AssertJSONPath("data.0.name", "Indoor")
	client.PostJSON("/api/v1/areas", map[string]any{"name": "Outdoor", "sort_order": 1}).
		AssertCreated().
		AssertJSONPath("data.position_x", "65.00").
		AssertJSONPath("data.position_y", "0.00").
		AssertJSONPath("data.width", "35.00").
		AssertJSONPath("data.height", "100.00")
	outdoor, err := model.Query[models.FloorArea]().WhereEq("name", "Outdoor").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if width := fetch[models.FloorArea](t, client, inside.ID).Width; width.Cmp(numeric.FromInt(65)) != 0 {
		t.Fatalf("expected Indoor to shrink to 65, got %s", width)
	}

	var token string
	client.PostJSON("/api/v1/tables", map[string]any{
		"floor_area_id": outdoor.ID, "label": "T1", "capacity": 4, "shape": "rectangle",
		"rotation": 90, "position_x": 20, "position_y": 30,
	}).
		AssertCreated().
		AssertJSONPath("data.rotation", 90).
		AssertJSONPath("data.floor_area_id", outdoor.ID).
		AssertJSONPath("data.position_x", "20.00").
		AssertJSONPath("data.qr_enabled", true).
		AssertJSONPathWhere("data.qr_token", func(value string) bool {
			token = value
			return tokenPattern.MatchString(value)
		})
	table, err := model.Query[models.DiningTable]().WhereEq("label", "T1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if token != *table.QRToken {
		t.Fatalf("response token %q does not match the stored token", token)
	}

	client.DeleteJSON(fmt.Sprintf("/api/v1/areas/%d", outdoor.ID)).AssertConflict()

	client.PostJSON("/api/v1/tables", map[string]any{
		"floor_area_id": 9999, "label": "T1", "capacity": 40, "shape": "triangle",
		"rotation": 45, "position_x": 120, "position_y": 30,
	}).AssertUnprocessable().
		AssertInvalid("floor_area_id", "label", "capacity", "shape", "rotation", "position_x")

	client.PutJSON(fmt.Sprintf("/api/v1/tables/%d", table.ID), map[string]any{
		"floor_area_id": inside.ID, "label": "T1", "capacity": 4, "shape": "square",
		"rotation": 180, "position_x": 65.5, "position_y": 40,
	}).AssertOK().
		AssertJSONPath("data.position_x", "65.50").
		AssertJSONPath("data.position_y", "40.00").
		AssertJSONPath("data.rotation", 180).
		AssertJSONPath("data.shape", "square").
		AssertJSONPath("data.qr_token", token)

	client.GetJSON("/api/v1/tables").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON(fmt.Sprintf("/api/v1/tables/%d", table.ID)).AssertOK().AssertJSONPath("data.label", "T1")
	client.DeleteJSON(fmt.Sprintf("/api/v1/areas/%d", outdoor.ID)).AssertNoContent()
	client.DeleteJSON(fmt.Sprintf("/api/v1/tables/%d", table.ID)).AssertNoContent()
	client.AssertDatabaseCount("dining_tables", 0)
}

func TestTableLabelsAreUniqueExceptForTheTableItself(t *testing.T) {
	client := ownerClient(t)
	area := indoor(client)
	first := client.Create(factories.DiningTable, factories.InArea(area), func(table *models.DiningTable) { table.Label = "A1" })
	second := client.Create(factories.DiningTable, factories.InArea(area), func(table *models.DiningTable) { table.Label = "A2" })
	payload := func(label string) map[string]any {
		return map[string]any{
			"floor_area_id": area.ID, "label": label, "capacity": 2, "shape": "round",
			"rotation": 0, "position_x": 10, "position_y": 10,
		}
	}

	client.PutJSON(fmt.Sprintf("/api/v1/tables/%d", first.ID), payload("A1")).AssertOK().AssertJSONPath("data.rotation", 0)
	client.PutJSON(fmt.Sprintf("/api/v1/tables/%d", first.ID), payload("A2")).AssertUnprocessable().AssertInvalid("label")
	client.PostJSON("/api/v1/tables", payload("A2")).AssertUnprocessable().AssertInvalid("label")
	client.PostJSON("/api/v1/tables", map[string]any{"label": "A3"}).AssertUnprocessable().
		AssertInvalid("capacity", "shape", "rotation")
	client.PostJSON("/api/v1/tables", map[string]any{"label": "A3", "floor_area_id": area.ID, "capacity": 2, "shape": "round", "rotation": 0}).
		AssertUnprocessable().AssertInvalid("position_x", "position_y")
	client.AssertModelExists(&second)
}

func TestFloorAreasCanBeRenamedAndValidated(t *testing.T) {
	client := ownerClient(t)
	only := indoor(client)

	client.DeleteJSON(fmt.Sprintf("/api/v1/areas/%d", only.ID)).AssertConflict().
		AssertJSONPath("message", "Keep at least one floor area.")

	client.PostJSON("/api/v1/areas", map[string]any{"name": "Patio", "sort_order": 2}).AssertCreated()
	patio, err := model.Query[models.FloorArea]().WhereEq("name", "Patio").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.PutJSON(fmt.Sprintf("/api/v1/areas/%d", patio.ID), map[string]any{"name": "Outdoor", "sort_order": 1}).
		AssertOK().
		AssertJSONPath("data.name", "Outdoor").
		AssertJSONPath("data.sort_order", 1).
		AssertJSONPath("data.position_x", "65.00")

	client.PutJSON(fmt.Sprintf("/api/v1/areas/%d", patio.ID), map[string]any{"name": "Outdoor", "sort_order": 1}).AssertOK()
	client.PostJSON("/api/v1/areas", map[string]any{"name": "Outdoor", "sort_order": 3}).
		AssertUnprocessable().AssertInvalid("name")
	client.PostJSON("/api/v1/areas", map[string]any{"name": "Roof"}).AssertUnprocessable().AssertInvalid("sort_order")
	client.PostJSON("/api/v1/areas", map[string]any{"name": "Roof", "sort_order": 4, "width": 5}).
		AssertUnprocessable().AssertInvalid("width")

	client.DeleteJSON(fmt.Sprintf("/api/v1/areas/%d", patio.ID)).AssertNoContent()
	client.GetJSON(fmt.Sprintf("/api/v1/areas/%d", patio.ID)).AssertNotFound()
}

func TestAreasWithTablesCannotBeDeleted(t *testing.T) {
	client := ownerClient(t)
	area := indoor(client)
	other := client.Create(factories.FloorArea)
	client.Create(factories.DiningTable, factories.InArea(other))

	client.DeleteJSON(fmt.Sprintf("/api/v1/areas/%d", other.ID)).AssertConflict().
		AssertJSONPath("message", "Move or remove the area tables first.")
	client.DeleteJSON(fmt.Sprintf("/api/v1/areas/%d", area.ID)).AssertNoContent()
}

func TestAreaListIsOrderedBySortOrderThenName(t *testing.T) {
	client := ownerClient(t)
	client.Create(factories.FloorArea, func(area *models.FloorArea) { area.Name = "B"; area.SortOrder = 1 })
	client.Create(factories.FloorArea, func(area *models.FloorArea) { area.Name = "C"; area.SortOrder = 0 })
	client.Create(factories.FloorArea, func(area *models.FloorArea) { area.Name = "A"; area.SortOrder = 1 })

	client.GetJSON("/api/v1/areas").AssertOK().
		AssertJSONPath("data.0.name", "C").
		AssertJSONPath("data.1.name", "A").
		AssertJSONPath("data.2.name", "B").
		AssertJSONPath("data.0.width", "50.00")
}

func TestSharedFloorAreaBoundsAndEntranceCanBeSaved(t *testing.T) {
	client := ownerClient(t)
	inside := indoor(client)

	client.PostJSON("/api/v1/areas", map[string]any{
		"name": "Outdoor", "sort_order": 1,
		"position_x": 0, "position_y": 70, "width": 100, "height": 30,
	}).AssertCreated().AssertJSONPath("data.height", "30.00")
	outdoor, err := model.Query[models.FloorArea]().WhereEq("name", "Outdoor").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if width := fetch[models.FloorArea](t, client, inside.ID).Width; width.Cmp(numeric.FromInt(100)) != 0 {
		t.Fatalf("Indoor should keep its width when the new area is not at the default position, got %s", width)
	}

	client.PutJSON(fmt.Sprintf("/api/v1/areas/%d", inside.ID), map[string]any{
		"name": "Indoor", "sort_order": 0,
		"position_x": 0, "position_y": 0, "width": 100, "height": 70,
	}).AssertOK().AssertJSONPath("data.width", "100.00")

	client.PutJSON(fmt.Sprintf("/api/v1/areas/%d", outdoor.ID), map[string]any{
		"name": "Outdoor", "sort_order": 1,
		"position_x": 80, "position_y": 0, "width": 30, "height": 100,
	}).AssertUnprocessable().AssertInvalid("position_x").
		AssertInvalidMessage("position_x", "The area must fit inside the floor plan.")

	client.GetJSON("/api/v1/layout").AssertOK().
		AssertJSONPath("data.entrance_x", "50.00").
		AssertJSONPath("data.entrance_y", "100.00")
	client.PutJSON("/api/v1/layout", map[string]any{"entrance_x": 50, "entrance_y": 50}).AssertOK().
		AssertJSONPath("data.entrance_x", "50.00").
		AssertJSONPath("data.entrance_y", "50.00")
	client.GetJSON("/api/v1/layout").AssertOK().AssertJSONPath("data.entrance_y", "50.00")
	client.PutJSON("/api/v1/layout", map[string]any{"entrance_x": -1, "entrance_y": 120}).
		AssertUnprocessable().AssertInvalid("entrance_x", "entrance_y")
	client.PutJSON("/api/v1/layout", map[string]any{"entrance_x": 0, "entrance_y": 0}).AssertOK().
		AssertJSONPath("data.entrance_x", "0.00").
		AssertJSONPath("data.entrance_y", "0.00")
	client.AssertDatabaseCount("floor_layouts", 1)
}

func TestPartialAreaUpdateKeepsOtherBounds(t *testing.T) {
	client := ownerClient(t)
	area := client.Create(factories.FloorArea, factories.Bounds(10, 20, 30, 40))

	client.PutJSON(fmt.Sprintf("/api/v1/areas/%d", area.ID), map[string]any{
		"name": area.Name, "sort_order": 0, "width": 50.5,
	}).AssertOK().
		AssertJSONPath("data.position_x", "10.00").
		AssertJSONPath("data.position_y", "20.00").
		AssertJSONPath("data.width", "50.50").
		AssertJSONPath("data.height", "40.00")

	client.PutJSON(fmt.Sprintf("/api/v1/areas/%d", area.ID), map[string]any{
		"name": area.Name, "sort_order": 0, "height": 85,
	}).AssertUnprocessable().AssertInvalid("position_x")
}

func TestFactoryTablesCanBeReadFromTheApi(t *testing.T) {
	client := ownerClient(t)
	area := client.Create(factories.FloorArea)
	table := client.Create(factories.DiningTable, factories.InArea(area))

	if table.QRToken == nil || !tokenPattern.MatchString(*table.QRToken) || !table.QREnabled {
		t.Fatalf("new tables must get an enabled 64 character QR token, got %+v", table)
	}
	client.GetJSON("/api/v1/tables").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.qr_token", *table.QRToken).
		AssertJSONPath("data.0.qr_enabled", true)
}

func TestTablesWithOrderOrVisitHistoryCannotBeDeleted(t *testing.T) {
	client := ownerClient(t)
	area := client.Create(factories.FloorArea)
	ordered := client.Create(factories.DiningTable, factories.InArea(area))
	visited := client.Create(factories.DiningTable, factories.InArea(area))
	free := client.Create(factories.DiningTable, factories.InArea(area))

	if err := model.Create(client.Context(), &models.Order{DiningTableID: &ordered.ID, Total: numeric.FromInt(10)}); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(client.Context(), &models.TableVisit{DiningTableID: visited.ID}); err != nil {
		t.Fatal(err)
	}

	client.DeleteJSON(fmt.Sprintf("/api/v1/tables/%d", ordered.ID)).AssertConflict().
		AssertJSONPath("message", "This table has visit or order history and cannot be deleted.")
	client.DeleteJSON(fmt.Sprintf("/api/v1/tables/%d", visited.ID)).AssertConflict()
	client.DeleteJSON(fmt.Sprintf("/api/v1/tables/%d", free.ID)).AssertNoContent()
	client.AssertDatabaseCount("dining_tables", 2)
}

func TestQRAccessCanBeDisabledAndRotated(t *testing.T) {
	client := ownerClient(t)
	area := client.Create(factories.FloorArea)
	table := client.Create(factories.DiningTable, factories.InArea(area))
	oldToken := *table.QRToken
	base := fmt.Sprintf("/api/v1/tables/%d/qr", table.ID)

	client.PatchJSON(base, map[string]any{"qr_enabled": false}).AssertOK().
		AssertJSONPath("data.qr_enabled", false).
		AssertJSONPath("data.qr_token", oldToken)
	client.AssertDatabaseHas("dining_tables", db.Values{"id": table.ID, "qr_enabled": false})
	client.PatchJSON(base, map[string]any{}).AssertUnprocessable().AssertInvalid("qr_enabled")
	client.PatchJSON(base, map[string]any{"qr_enabled": true}).AssertOK().AssertJSONPath("data.qr_enabled", true)

	var newToken string
	client.PostJSON(base+"/rotate", nil).AssertOK().
		AssertJSONPathWhere("data.qr_token", func(value string) bool {
			newToken = value
			return tokenPattern.MatchString(value) && value != oldToken
		})
	if stored := fetch[models.DiningTable](t, client, table.ID); *stored.QRToken != newToken {
		t.Fatalf("rotated token %q was not stored (%q)", newToken, *stored.QRToken)
	}
}

func TestOnlyWorkspaceManagersCanManageTheFloor(t *testing.T) {
	client := tests.New(t)
	area := client.Create(factories.FloorArea)
	table := client.Create(factories.DiningTable, factories.InArea(area))
	tablePath := fmt.Sprintf("/api/v1/tables/%d", table.ID)

	client.GetJSON("/api/v1/tables").AssertUnauthorized()
	client.GetJSON("/api/v1/areas").AssertUnauthorized()

	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	kitchen := client.Create(factories.User, factories.Role(models.RoleKitchen))
	manager := client.Create(factories.User, factories.Role(models.RoleManager))

	client.ActingAs(&kitchen).GetJSON("/api/v1/tables").AssertForbidden()
	client.ActingAs(&waiter).GetJSON("/api/v1/areas").AssertForbidden()
	client.ActingAs(&waiter).GetJSON("/api/v1/layout").AssertForbidden()
	client.ActingAs(&waiter).DeleteJSON(tablePath).AssertForbidden()
	client.ActingAs(&waiter).PostJSON(tablePath+"/qr/rotate", nil).AssertForbidden()
	client.ActingAs(&waiter).PatchJSON(tablePath+"/qr", map[string]any{"qr_enabled": false}).AssertForbidden()

	client.ActingAs(&manager).GetJSON("/api/v1/tables").AssertOK().AssertJSONCount("data", 1)
	client.ActingAs(&manager).PostJSON(tablePath+"/qr/rotate", nil).AssertOK()
	client.ActingAs(&manager).DeleteJSON(tablePath).AssertNoContent()
}
