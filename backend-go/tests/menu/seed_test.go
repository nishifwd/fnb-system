package menu_test

import (
	"reflect"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestDemoMenuSeedingIsRepeatable(t *testing.T) {
	client := tests.New(t)
	client.Seed("menu_items")

	ctx := client.Context()
	americano, err := model.Query[models.MenuItem]().WhereEq("name", "Americano").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(ctx, &americano, db.Values{"price": "10.50"}); err != nil {
		t.Fatal(err)
	}
	client.Seed("menu_items")

	client.AssertDatabaseCount("menu_categories", 4).AssertDatabaseCount("menu_items", 11)

	americano, _ = model.Query[models.MenuItem]().WhereEq("name", "Americano").First(ctx)
	if got := americano.Price.Round(2).String(); got != "10.50" {
		t.Fatalf("expected the reseed to keep the price 10.50, got %s", got)
	}

	matcha, _ := model.Query[models.MenuItem]().WhereEq("name", "Iced Matcha Latte").First(ctx)
	want := models.DrinkOptions{Temperature: false, Sugar: true, Ice: true, Sizes: []string{"standard", "large"}}
	if !matcha.IsDrink || matcha.DrinkOptions == nil || !reflect.DeepEqual(matcha.DrinkOptions.V, want) {
		t.Fatalf("unexpected matcha latte: %+v", matcha)
	}

	water, _ := model.Query[models.MenuItem]().WhereEq("name", "Bottled Water").First(ctx)
	if !water.IsDrink || !reflect.DeepEqual(water.DrinkOptions.V.Sizes, []string{"standard"}) {
		t.Fatalf("unexpected bottled water: %+v", water)
	}

	sandwich, _ := model.Query[models.MenuItem]().WhereEq("name", "Chicken Sandwich").First(ctx)
	if sandwich.IsDrink || sandwich.DrinkOptions != nil {
		t.Fatalf("unexpected sandwich: %+v", sandwich)
	}
}
