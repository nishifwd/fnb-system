package menu_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMenuCategoriesAndItemsCanBeManaged(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	client = client.ActingAs(&owner)

	category := client.PostJSON("/api/v1/categories", map[string]any{
		"name": "Coffee", "sort_order": 0, "is_active": true,
	}).AssertCreated().JSON[one[models.MenuCategory]]().Data

	client.PostJSON("/api/v1/items", map[string]any{
		"menu_category_id": category.ID,
		"name":             "Flat White",
		"price":            -1,
		"is_available":     true,
		"is_drink":         true,
		"sort_order":       0,
	}).AssertUnprocessable().AssertInvalid("price")

	item := client.PostJSON("/api/v1/items", map[string]any{
		"menu_category_id": category.ID,
		"name":             "Flat White",
		"description":      "Espresso and milk",
		"price":            12.50,
		"is_available":     true,
		"is_drink":         true,
		"drink_options":    map[string]any{"temperature": true, "sugar": true, "ice": false, "sizes": []string{"large"}},
		"sort_order":       0,
	}).AssertCreated().
		AssertJSONPath("data.price", "12.50").
		AssertJSONPath("data.image_url", nil).
		AssertJSONPath("data.drink_options.sizes.0", "standard").
		AssertJSONPath("data.drink_options.sizes.1", "large").
		JSON[one[models.MenuItem]]().Data

	client.GetJSON("/api/v1/items").AssertOK().AssertJSONCount("data", 1)
	client.DeleteJSON("/api/v1/categories/"+id(category.ID)).AssertStatus(409).
		AssertJSONPath("message", "Remove the category items first.")

	client.PutJSON("/api/v1/items/"+id(item.ID), map[string]any{
		"menu_category_id": category.ID,
		"name":             "Iced Flat White",
		"description":      nil,
		"price":            13,
		"is_available":     false,
		"is_drink":         true,
		"drink_options":    map[string]any{"temperature": true, "sugar": false, "ice": true, "sizes": []string{"small"}},
		"sort_order":       1,
	}).AssertOK().
		AssertJSONPath("data.is_available", false).
		AssertJSONPath("data.description", nil).
		AssertJSONPath("data.price", "13.00").
		AssertJSONPath("data.drink_options.sizes.1", "small")

	client.PutJSON("/api/v1/items/"+id(item.ID), map[string]any{
		"menu_category_id": category.ID, "name": "Iced Flat White", "price": 13,
		"is_available": true, "is_drink": false,
		"drink_options": map[string]any{"ice": true}, "sort_order": 1,
	}).AssertUnprocessable().AssertInvalid("drink_options").
		AssertInvalidMessage("drink_options", "Drink options are only available for drinks.")

	client.DeleteJSON("/api/v1/items/" + id(item.ID)).AssertNoContent()
	client.DeleteJSON("/api/v1/categories/" + id(category.ID)).AssertNoContent()
	client.AssertDatabaseCount("menu_items", 0).AssertDatabaseCount("menu_categories", 0)
}

func TestDrinkWithoutConfiguredChoicesHasStandardSize(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	category := client.Create(factories.MenuCategory)

	client.ActingAs(&owner).PostJSON("/api/v1/items", map[string]any{
		"menu_category_id": category.ID,
		"name":             "Black Coffee",
		"price":            8,
		"is_available":     true,
		"is_drink":         true,
		"sort_order":       0,
	}).AssertCreated().
		AssertJSONPath("data.drink_options.temperature", false).
		AssertJSONPath("data.drink_options.sizes.0", "standard")
}

func TestDrinkOptionsAreValidated(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	category := client.Create(factories.MenuCategory)
	client = client.ActingAs(&owner)

	item := func(options map[string]any) map[string]any {
		return map[string]any{
			"menu_category_id": category.ID, "name": "Tea", "price": 5,
			"is_available": true, "is_drink": true, "drink_options": options,
		}
	}

	client.PostJSON("/api/v1/items", item(map[string]any{"sizes": []string{"huge"}})).
		AssertUnprocessable().AssertInvalid("drink_options.sizes.0")
	client.PostJSON("/api/v1/items", item(map[string]any{"sizes": []string{"small", "small"}})).
		AssertUnprocessable().AssertInvalid("drink_options.sizes.0")
	client.PostJSON("/api/v1/items", item(map[string]any{"sizes": []string{"small", "standard", "large", "small"}})).
		AssertUnprocessable().AssertInvalid("drink_options.sizes")
	client.PostJSON("/api/v1/items", item(map[string]any{"foam": true})).
		AssertUnprocessable().AssertInvalid("drink_options")
	client.AssertDatabaseCount("menu_items", 0)
}

func TestNewCategoriesAndItemsReceiveAnOrderWithoutANumberInTheForm(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	client = client.ActingAs(&owner)

	first := client.PostJSON("/api/v1/categories", map[string]any{"name": "Coffee", "is_active": true}).
		AssertCreated().AssertJSONPath("data.sort_order", 0).JSON[one[models.MenuCategory]]().Data
	food := client.PostJSON("/api/v1/categories", map[string]any{"name": "Food", "is_active": true}).
		AssertCreated().AssertJSONPath("data.sort_order", 1).JSON[one[models.MenuCategory]]().Data

	espresso := client.PostJSON("/api/v1/items", map[string]any{
		"menu_category_id": first.ID, "name": "Espresso", "price": 7, "is_available": true, "is_drink": true,
	}).AssertCreated().AssertJSONPath("data.sort_order", 0).JSON[one[models.MenuItem]]().Data
	client.PostJSON("/api/v1/items", map[string]any{
		"menu_category_id": first.ID, "name": "Latte", "price": 12, "is_available": true, "is_drink": true,
	}).AssertCreated().AssertJSONPath("data.sort_order", 1)

	client.PutJSON("/api/v1/items/"+id(espresso.ID), map[string]any{
		"menu_category_id": id(first.ID), "name": "Espresso", "price": 8, "is_available": true, "is_drink": true,
	}).AssertOK().AssertJSONPath("data.sort_order", 0)

	client.PutJSON("/api/v1/items/"+id(espresso.ID), map[string]any{
		"menu_category_id": food.ID, "name": "Espresso", "price": 8, "is_available": true, "is_drink": true,
	}).AssertOK().AssertJSONPath("data.menu_category_id", food.ID).AssertJSONPath("data.sort_order", 0)

	client.PutJSON("/api/v1/categories/"+id(first.ID), map[string]any{"name": "Coffee", "is_active": false}).
		AssertOK().AssertJSONPath("data.sort_order", 0).AssertJSONPath("data.is_active", false)
}

func TestCategoryNamesMustBeUnique(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	existing := client.Create(factories.MenuCategory)
	other := client.Create(factories.MenuCategory)
	client = client.ActingAs(&owner)

	client.PostJSON("/api/v1/categories", map[string]any{"name": existing.Name, "is_active": true}).
		AssertUnprocessable().AssertInvalid("name")
	client.PostJSON("/api/v1/categories", map[string]any{"name": "Soups"}).
		AssertUnprocessable().AssertInvalid("is_active")
	client.PutJSON("/api/v1/categories/"+id(other.ID), map[string]any{"name": existing.Name, "is_active": true}).
		AssertUnprocessable().AssertInvalid("name")
	client.PutJSON("/api/v1/categories/"+id(other.ID), map[string]any{"name": other.Name, "is_active": true}).
		AssertOK()
}

func TestItemsRequireAnExistingCategory(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client = client.ActingAs(&owner)
	client.PostJSON("/api/v1/items", map[string]any{
		"menu_category_id": 9999, "name": "Ghost", "price": 5, "is_available": true, "is_drink": false,
	}).AssertUnprocessable().AssertInvalid("menu_category_id")
	client.PostJSON("/api/v1/items", map[string]any{}).
		AssertUnprocessable().AssertInvalid("menu_category_id", "name", "price", "is_available", "is_drink")
}

func TestFactoryRecordsCanBeReadFromTheApi(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	category := client.Create(factories.MenuCategory)
	item := client.Create(factories.MenuItem, factories.InCategory(category))

	client = client.ActingAs(&owner)
	client.GetJSON("/api/v1/categories").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON("/api/v1/items").AssertOK().AssertJSONCount("data", 1)
	client.GetJSON("/api/v1/items/"+id(item.ID)).AssertOK().AssertJSONPath("data.id", item.ID)
	client.GetJSON("/api/v1/categories/"+id(category.ID)).AssertOK().AssertJSONPath("data.name", category.Name)
}

func TestOnlyWorkspaceManagersCanManageTheMenu(t *testing.T) {
	client := tests.New(t)
	category := client.Create(factories.MenuCategory)

	client.GetJSON("/api/v1/categories").AssertUnauthorized()
	client.GetJSON("/api/v1/items").AssertUnauthorized()

	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	client = client.ActingAs(&waiter)
	client.GetJSON("/api/v1/categories").AssertForbidden()
	client.PostJSON("/api/v1/items", map[string]any{"menu_category_id": category.ID}).AssertForbidden()
	client.DeleteJSON("/api/v1/categories/" + id(category.ID)).AssertForbidden()

	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	client.ActingAs(&manager).GetJSON("/api/v1/categories").AssertOK()
}

func TestItemPricesAreValidatedAndStoredWithTwoDecimals(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	category := client.Create(factories.MenuCategory)
	client = client.ActingAs(&owner)

	item := func(price any) map[string]any {
		return map[string]any{
			"menu_category_id": category.ID, "name": "Cake", "price": price, "is_available": true, "is_drink": false,
		}
	}

	client.PostJSON("/api/v1/items", item("abc")).AssertUnprocessable().AssertInvalid("price")
	client.PostJSON("/api/v1/items", item(100000000)).AssertUnprocessable().AssertInvalid("price")
	client.PostJSON("/api/v1/items", map[string]any{
		"menu_category_id": category.ID, "name": "Cake", "is_available": true, "is_drink": false,
	}).AssertUnprocessable().AssertInvalid("price")
	client.PostJSON("/api/v1/items", item("12.5")).AssertCreated().AssertJSONPath("data.price", "12.50")
	client.PostJSON("/api/v1/items", item(0)).AssertCreated().AssertJSONPath("data.price", "0.00").
		AssertJSONPath("data.drink_options", nil)
}
