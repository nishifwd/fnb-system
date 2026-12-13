package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDatabaseSeedersBuildTheDemoCafe(t *testing.T) {
	client := tests.New(t)
	client.Seed()
	client.Seed()

	ctx := client.Context()
	areas, err := model.Query[models.FloorArea]().Get(ctx)
	if err != nil || len(areas) != 2 {
		t.Fatalf("areas = %d, err = %v", len(areas), err)
	}
	tables, err := model.Query[models.DiningTable]().Get(ctx)
	if err != nil || len(tables) != 3 {
		t.Fatalf("tables = %d, err = %v", len(tables), err)
	}
	items, err := model.Query[models.MenuItem]().Get(ctx)
	if err != nil || len(items) == 0 {
		t.Fatalf("items = %d, err = %v", len(items), err)
	}
}
