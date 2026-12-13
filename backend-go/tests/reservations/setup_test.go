package reservations_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/tests"
)

func hours(open, close string) models.DayHours {
	return models.DayHours{Open: &open, Close: &close}
}

func closedDay() models.DayHours {
	return models.DayHours{Closed: true}
}

func weekHours(days map[string]models.DayHours) *db.JSON[map[string]models.DayHours] {
	return &db.JSON[map[string]models.DayHours]{V: days}
}

func createBusiness(t *testing.T, client *laraveltest.Client, change func(*models.BusinessProfile)) models.BusinessProfile {
	t.Helper()

	business := models.BusinessProfile{ID: 1, Name: "Kopi Corner", Timezone: "Asia/Kuala_Lumpur", ServiceMode: "both"}
	change(&business)
	create(t, client, &business)

	return business
}

func createTable(t *testing.T, client *laraveltest.Client, label string, capacity int64) models.DiningTable {
	t.Helper()

	table := models.DiningTable{Label: label, Capacity: capacity}
	create(t, client, &table)

	return table
}

func createCategory(t *testing.T, client *laraveltest.Client, name string, sortOrder int64, active bool) models.MenuCategory {
	t.Helper()

	category := models.MenuCategory{Name: name, SortOrder: sortOrder, IsActive: active}
	create(t, client, &category)
	if !active {
		update(t, client, &category, db.Values{"is_active": false})
	}

	return category
}

func createItem(t *testing.T, client *laraveltest.Client, category models.MenuCategory, name string, price string, available, drink bool) models.MenuItem {
	t.Helper()

	cost, err := numeric.Parse(price)
	if err != nil {
		t.Fatal(err)
	}
	item := models.MenuItem{MenuCategoryID: category.ID, Name: name, Price: cost, IsAvailable: available, IsDrink: drink}
	create(t, client, &item)
	if !available {
		update(t, client, &item, db.Values{"is_available": false})
	}

	return item
}

func create[T any](t *testing.T, client *laraveltest.Client, row *T) {
	t.Helper()

	if err := model.Create(client.Context(), row); err != nil {
		t.Fatal(err)
	}
}

var at = tests.At

func update[T any](t *testing.T, client *laraveltest.Client, row *T, values db.Values) {
	t.Helper()

	if err := model.Update(client.Context(), row, values); err != nil {
		t.Fatal(err)
	}
}
