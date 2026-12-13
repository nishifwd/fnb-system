package feature_test

import (
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestExplicitFalseFlagsAreSaved(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	api := client.ActingAs(&owner)

	category := api.PostJSON("/api/v1/categories", map[string]any{"name": "Hidden", "is_active": false}).
		AssertCreated().AssertJSONPath("data.is_active", false)
	categoryID := category.JSON[struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}]().Data.ID

	api.PostJSON("/api/v1/items", map[string]any{
		"menu_category_id": categoryID, "name": "Sold out", "price": "9.50", "is_available": false, "is_drink": false,
	}).AssertCreated().AssertJSONPath("data.is_available", false)

	api.GetJSON("/api/v1/items").AssertOK().AssertJSONPath("data.0.is_available", false)
	api.GetJSON("/api/v1/categories").AssertOK().AssertJSONPath("data.0.is_active", false)
}

func TestNewTablesHaveQROrderingEnabled(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	api := client.ActingAs(&owner)
	area := client.Create(factories.FloorArea)

	api.PostJSON("/api/v1/tables", map[string]any{"label": "T1", "capacity": 2, "shape": "round", "position_x": 10, "position_y": 10, "floor_area_id": area.ID, "rotation": 0}).
		AssertCreated().AssertJSONPath("data.qr_enabled", true)
}
