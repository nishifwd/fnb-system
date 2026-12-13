package reservations_test

import (
	"slices"
	"testing"

	"app/models"
	"app/popularity"
	"app/tests"
)

func TestBestSellersIgnoreOldOrdersAndLimitTheList(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(at("2026-11-11 02:00:00"))
	category := createCategory(t, client, "Food", 0, true)
	table := createTable(t, client, "T1", 4)

	recent := models.Order{DiningTableID: &table.ID}
	create(t, client, &recent)
	old := models.Order{DiningTableID: &table.ID, CreatedAt: at("2026-09-01 02:00:00")}
	create(t, client, &old)

	for _, line := range []struct {
		name     string
		order    models.Order
		quantity int64
	}{{"Nasi Lemak", recent, 3}, {"Roti Canai", recent, 3}, {"Teh Tarik", recent, 1}, {"Old Favourite", old, 50}} {
		item := createItem(t, client, category, line.name, "5", true, false)
		row := models.OrderItem{OrderID: line.order.ID, MenuItemID: &item.ID, Name: line.name, UnitPrice: item.Price, Quantity: line.quantity, LineTotal: item.Price}
		create(t, client, &row)
	}

	names, err := popularity.TopItemNames(client.Context(), popularity.DefaultLimit, popularity.DefaultDays)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Nasi Lemak", "Roti Canai", "Teh Tarik"}; !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}

	names, err = popularity.TopItemNames(client.Context(), 1, popularity.DefaultDays)
	if err != nil || !slices.Equal(names, []string{"Nasi Lemak"}) {
		t.Errorf("names = %v, %v", names, err)
	}
}
