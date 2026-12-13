package menu_test

import (
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type one[T any] struct {
	Data T `json:"data"`
}

type imageResource struct {
	ImageURL string `json:"image_url"`
}

func id(value int64) string {
	return strconv.FormatInt(value, 10)
}

func imageURL(item models.MenuItem) string {
	return "/api/v1/items/" + id(item.ID) + "/image"
}

func TestManagerCanUploadReplaceAndRemoveACustomerVisibleMenuImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local")).WithHeader("Accept", "application/json")
	category := client.Create(factories.MenuCategory)
	item := client.Create(factories.MenuItem, factories.InCategory(category))
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	disk := client.Disk("local")

	client.Get(imageURL(item)).AssertNotFound()

	client = client.ActingAs(&manager)
	first := client.Upload(imageURL(item), nil, webtest.FakeImage("image", "latte.png", 40, 40)).
		AssertOK().
		AssertJSONPathWhere("data.image_url", func(url string) bool { return len(url) > len(imageURL(item)) }).
		JSON[one[imageResource]]().Data.ImageURL
	firstPath := storedPath(t, client, item)
	disk.AssertExists(firstPath)

	client.Get(first).AssertOK().
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeaderContains("Cache-Control", "no-store")
	client.GetJSON("/api/v1/items/"+id(item.ID)).AssertOK().AssertJSONPath("data.image_url", first)

	second := client.Upload(imageURL(item), nil, webtest.FakeImage("image", "new-latte.png", 40, 40)).
		AssertOK().
		JSON[one[imageResource]]().Data.ImageURL
	if first == second {
		t.Fatalf("expected a new image url, got %s twice", first)
	}
	disk.AssertMissing(firstPath)
	disk.AssertExists(storedPath(t, client, item))

	client.DeleteJSON(imageURL(item)).AssertNoContent()
	client.Get(imageURL(item)).AssertNotFound()
	client.GetJSON("/api/v1/items/"+id(item.ID)).AssertJSONPath("data.image_url", nil)
}

func TestMenuImagesAreServedWithoutLoggingIn(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local")).WithHeader("Accept", "application/json")
	category := client.Create(factories.MenuCategory)
	item := client.Create(factories.MenuItem, factories.InCategory(category))
	manager := client.Create(factories.User, factories.Role(models.RoleManager))

	client.ActingAs(&manager).Upload(imageURL(item), nil, webtest.FakeImage("image", "latte.png", 40, 40)).AssertOK()
	client.NewBrowser().Get(imageURL(item)).AssertOK()
}

func TestOnlyManagersCanChangeMenuImagesAndUploadsAreValidated(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local")).WithHeader("Accept", "application/json")
	category := client.Create(factories.MenuCategory)
	item := client.Create(factories.MenuItem, factories.InCategory(category))
	image := webtest.FakeImage("image", "item.png", 40, 40)

	client.Upload(imageURL(item), nil, image).AssertUnauthorized()

	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	client = client.ActingAs(&waiter)
	client.Upload(imageURL(item), nil, image).AssertForbidden()
	client.DeleteJSON(imageURL(item)).AssertForbidden()

	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	client = client.ActingAs(&manager)
	client.Upload(imageURL(item), nil, webtest.File{Field: "image", Name: "item.svg", Content: []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)}).
		AssertUnprocessable().AssertInvalid("image")
	client.Upload(imageURL(item), nil, webtest.File{Field: "image", Name: "item.gif", Content: gifBytes}).
		AssertUnprocessable().AssertInvalid("image")
	client.Upload(imageURL(item), nil, webtest.FakeFile("image", "item.png", 2049)).
		AssertUnprocessable().AssertInvalid("image")
	client.Upload(imageURL(item), nil).AssertUnprocessable().AssertInvalid("image")
	client.Upload("/api/v1/items/9999/image", nil, image).AssertNotFound()

	if path := storedPath(t, client, item); path != "" {
		t.Fatalf("expected no stored image, got %s", path)
	}
}

func TestDeletingAnItemRemovesItsImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local")).WithHeader("Accept", "application/json")
	category := client.Create(factories.MenuCategory)
	item := client.Create(factories.MenuItem, factories.InCategory(category))
	manager := client.Create(factories.User, factories.Role(models.RoleManager))

	client = client.ActingAs(&manager)
	client.Upload(imageURL(item), nil, webtest.FakeImage("image", "item.png", 40, 40)).AssertOK()
	path := storedPath(t, client, item)
	client.Disk("local").AssertExists(path)

	client.DeleteJSON("/api/v1/items/" + id(item.ID)).AssertNoContent()
	client.Disk("local").AssertMissing(path)
}

var gifBytes = []byte("GIF89a\x01\x00\x01\x00\x80\x00\x00\x00\x00\x00\xff\xff\xff!\xf9\x04\x01\x00\x00\x00\x00,\x00\x00\x00\x00\x01\x00\x01\x00\x00\x02\x02D\x01\x00;")

func storedPath(t *testing.T, client *laraveltest.Client, item models.MenuItem) string {
	t.Helper()

	stored, err := model.Find[models.MenuItem](client.Context(), item.ID)
	if err != nil {
		t.Fatal(err)
	}
	if stored.ImagePath == nil {
		return ""
	}

	return *stored.ImagePath
}
