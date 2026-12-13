package service_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/str"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type resource[T any] struct {
	Data T `json:"data"`
}

type created struct {
	ID int64 `json:"id"`
}

func actingAs(client *laraveltest.Client, role string) *laraveltest.Client {
	user := client.Create(factories.User, factories.Role(role))

	return client.ActingAs(&user)
}

func newTable(client *laraveltest.Client) models.DiningTable {
	return client.Create(factories.ServiceTable)
}

func newItem(client *laraveltest.Client, price string, mutate ...func(*models.MenuItem)) models.MenuItem {
	category := client.Create(factories.ServiceCategory)

	return client.Create(factories.ServiceMenuItem, func(item *models.MenuItem) {
		item.MenuCategoryID = category.ID
		item.Price = numeric.MustParse(price)
		for _, change := range mutate {
			change(item)
		}
	})
}

func newDrink(client *laraveltest.Client, price string, options *models.DrinkOptions) models.MenuItem {
	return newItem(client, price, func(item *models.MenuItem) {
		item.IsDrink = true
		if options != nil {
			item.DrinkOptions = new(db.NewJSON(*options))
		}
	})
}

func allOptions() *models.DrinkOptions {
	return &models.DrinkOptions{Temperature: true, Sugar: true, Ice: true, Sizes: []string{"standard", "large"}}
}

func newOrder(client *laraveltest.Client, total string, mutate ...func(*models.Order)) models.Order {
	table := newTable(client)

	return client.Create(factories.ServiceOrder, func(order *models.Order) {
		order.DiningTableID = &table.ID
		order.Total = numeric.MustParse(total)
		for _, change := range mutate {
			change(order)
		}
	})
}

func update[T any](t *testing.T, client *laraveltest.Client, row *T, values db.Values) {
	t.Helper()

	if err := model.Update(client.Context(), row, values); err != nil {
		t.Fatal(err)
	}
}

func fetch[T any](t *testing.T, client *laraveltest.Client, id int64) T {
	t.Helper()

	row, err := model.Find[T](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return row
}

func newClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	return tests.New(t)
}

func orderURL(id int64, suffix string) string {
	return fmt.Sprintf("/api/v1/orders/%d%s", id, suffix)
}

func billingURL(id int64, suffix string) string {
	return fmt.Sprintf("/api/v1/billing/orders/%d%s", id, suffix)
}

func orderKey() string {
	return str.UUID()
}
