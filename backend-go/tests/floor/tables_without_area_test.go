package floor_test

import (
	"fmt"
	"testing"

	"app/database/factories"
	"app/models"
)

func TestTablesCanExistWithoutAFloorArea(t *testing.T) {
	client := ownerClient(t)
	area := indoor(client)

	client.PostJSON("/api/v1/tables", map[string]any{
		"floor_area_id": nil, "label": "Table 1", "capacity": 4, "shape": "round", "rotation": 0,
	}).AssertCreated().
		AssertJSONPath("data.floor_area_id", nil).
		AssertJSONPath("data.position_x", "0.00")

	placed := client.Create(factories.DiningTable, factories.InArea(area), func(table *models.DiningTable) { table.Label = "A1" })
	client.PutJSON(fmt.Sprintf("/api/v1/tables/%d", placed.ID), map[string]any{
		"floor_area_id": nil, "label": "A1", "capacity": 4, "shape": "round", "rotation": 0,
	}).AssertOK().AssertJSONPath("data.floor_area_id", nil)
	if fetch[models.DiningTable](t, client, placed.ID).FloorAreaID != nil {
		t.Fatal("expected the table to be taken off the floor plan")
	}

	client.PutJSON(fmt.Sprintf("/api/v1/tables/%d", placed.ID), map[string]any{
		"floor_area_id": area.ID, "label": "A1", "capacity": 4, "shape": "round", "rotation": 0,
		"position_x": 30, "position_y": 40,
	}).AssertOK().AssertJSONPath("data.floor_area_id", area.ID).AssertJSONPath("data.position_x", "30.00")
}

func TestTablesWithoutAnAreaAreOfferedToWaiters(t *testing.T) {
	client := ownerClient(t)
	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 2}).AssertCreated()

	client.GetJSON("/api/v1/service/catalog").AssertOK().
		AssertJSONCount("data.tables", 2).
		AssertJSONPath("data.tables.0.area", "Unassigned").
		AssertJSONPath("data.tables.0.floor_area_id", nil)
}

func TestTablesCanBeAddedInBatches(t *testing.T) {
	client := ownerClient(t)

	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 3, "capacity": 6}).AssertCreated().
		AssertJSONCount("data", 3).
		AssertJSONPath("data.0.label", "Table 1").
		AssertJSONPath("data.2.label", "Table 3").
		AssertJSONPath("data.0.capacity", 6).
		AssertJSONPath("data.0.floor_area_id", nil).
		AssertJSONPath("data.0.qr_enabled", true)
	client.AssertDatabaseCount("dining_tables", 3)

	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 2}).AssertCreated().
		AssertJSONPath("data.0.label", "Table 4").
		AssertJSONPath("data.1.label", "Table 5").
		AssertJSONPath("data.0.capacity", 4)

	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 2, "prefix": "Patio"}).AssertCreated().
		AssertJSONPath("data.0.label", "Patio 1")
	client.AssertDatabaseCount("dining_tables", 7)
}

func TestBatchNumberingSkipsLabelsAlreadyInUse(t *testing.T) {
	client := ownerClient(t)
	area := indoor(client)
	for _, label := range []string{"Table 2", "Table 4", "T1"} {
		client.Create(factories.DiningTable, factories.InArea(area), func(table *models.DiningTable) { table.Label = label })
	}

	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 2}).AssertCreated().
		AssertJSONPath("data.0.label", "Table 5").
		AssertJSONPath("data.1.label", "Table 6")
}

func TestBatchRejectsInvalidInput(t *testing.T) {
	client := ownerClient(t)

	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 0}).AssertUnprocessable().AssertInvalid("count")
	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 51}).AssertUnprocessable().AssertInvalid("count")
	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 2, "capacity": 21}).AssertUnprocessable().AssertInvalid("capacity")
	client.PostJSON("/api/v1/tables/batch", map[string]any{"count": 2, "prefix": "a very long prefix that goes well past the limit of forty chars"}).
		AssertUnprocessable().AssertInvalid("prefix")
	client.AssertDatabaseCount("dining_tables", 0)
}
