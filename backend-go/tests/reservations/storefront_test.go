package reservations_test

import (
	"crypto/sha1"
	"encoding/hex"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/storage"

	"app/models"
	"app/tests"
)

func storefrontClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	createBusiness(t, client, func(business *models.BusinessProfile) {
		phone, address, note, about := "03-1111 2222", "12 Jalan Bunga", "Chicken from halal suppliers.", "A small kopitiam."
		business.Phone = &phone
		business.Address = &address
		business.HalalStatus = "muslim_friendly"
		business.HalalNote = &note
		business.About = &about
		business.OpeningHours = weekHours(map[string]models.DayHours{
			"mon": closedDay(),
			"tue": hours("10:00", "22:00"),
			"wed": hours("10:00", "22:00"),
			"thu": hours("10:00", "22:00"),
			"fri": hours("10:00", "23:00"),
			"sat": hours("09:00", "23:00"),
			"sun": hours("09:00", "23:00"),
		})
	})

	return client
}

func TestShowsTheStoreProfileHoursAndOpenStatusWithoutLoggingIn(t *testing.T) {
	client := storefrontClient(t)
	// Wednesday 11 November 2026, 15:00 in Kuala Lumpur.
	client.TravelTo(at("2026-11-11 07:00:00"))

	client.GetJSON("/api/v1/customer/store").AssertOK().
		AssertJSONPath("data.name", "Kopi Corner").
		AssertJSONPath("data.about", "A small kopitiam.").
		AssertJSONPath("data.address", "12 Jalan Bunga").
		AssertJSONPath("data.phone", "03-1111 2222").
		AssertJSONPath("data.currency", "MYR").
		AssertJSONPath("data.halal.label", "Muslim-friendly").
		AssertJSONPath("data.halal.note", "Chicken from halal suppliers.").
		AssertJSONPath("data.today", "wed").
		AssertJSONPath("data.local_time", "15:00").
		AssertJSONPath("data.open_now", true).
		AssertJSONPath("data.status_text", "Open now · closes 22:00").
		AssertJSONPath("data.hours.0", map[string]any{"day": "mon", "label": "Monday", "open": nil, "close": nil}).
		AssertJSONPath("data.hours.4.close", "23:00").
		AssertJSONPath("data.bookings_enabled", true).
		AssertJSONPath("data.logo_url", nil).
		AssertJSONPath("data.best_sellers", []any{}).
		AssertJSONPath("data.menu", []any{})
}

func TestTellsCustomersWhenAClosedStoreOpensNext(t *testing.T) {
	client := storefrontClient(t)

	// Saturday 14 November 2026, 23:30: Sunday opens tomorrow.
	client.TravelTo(at("2026-11-14 15:30:00"))
	client.GetJSON("/api/v1/customer/store").AssertJSONPath("data.status_text", "Closed · opens tomorrow 09:00")

	// Sunday 15 November 2026, 23:30 in Kuala Lumpur: Monday is closed, so the next opening is Tuesday.
	client.TravelTo(at("2026-11-15 15:30:00"))
	client.GetJSON("/api/v1/customer/store").
		AssertJSONPath("data.open_now", false).
		AssertJSONPath("data.status_text", "Closed · opens Tuesday 10:00")

	// Tuesday 17 November 2026, 08:00: opens later the same day.
	client.TravelTo(at("2026-11-17 00:00:00"))
	client.GetJSON("/api/v1/customer/store").AssertJSONPath("data.status_text", "Closed · opens today 10:00")
}

func TestListsOnlyOrderableItemsGroupedByCategoryWithBestSellers(t *testing.T) {
	client := storefrontClient(t)
	coffee := createCategory(t, client, "Coffee", 0, true)
	food := createCategory(t, client, "Food", 1, true)
	hidden := createCategory(t, client, "Seasonal", 2, false)
	empty := createCategory(t, client, "Desserts", 3, true)
	flatWhite := createItem(t, client, coffee, "Flat White", "12", true, true)
	nasiLemak := createItem(t, client, food, "Nasi Lemak", "15", true, false)
	soldOut := createItem(t, client, food, "Sold Out Soup", "9", false, false)
	createItem(t, client, hidden, "Pumpkin Latte", "10", true, true)
	createItem(t, client, empty, "Old Cake", "8", false, false)

	table := createTable(t, client, "T1", 4)
	order := models.Order{DiningTableID: &table.ID}
	create(t, client, &order)
	for _, line := range []struct {
		item     models.MenuItem
		price    string
		quantity int64
		drink    bool
	}{{flatWhite, "12", 2, true}, {nasiLemak, "15", 4, false}, {soldOut, "9", 9, false}} {
		row := models.OrderItem{OrderID: order.ID, MenuItemID: &line.item.ID, Name: line.item.Name, UnitPrice: line.item.Price, Quantity: line.quantity, LineTotal: line.item.Price, IsDrink: line.drink}
		create(t, client, &row)
	}

	response := client.GetJSON("/api/v1/customer/store").AssertOK().
		AssertJSONPath("data.best_sellers", []any{"Nasi Lemak", "Flat White"}).
		AssertJSONCount("data.menu", 2).
		AssertJSONPath("data.menu.0.name", "Coffee").
		AssertJSONPath("data.menu.0.items.0.name", "Flat White").
		AssertJSONPath("data.menu.0.items.0.price", "12.00").
		AssertJSONPath("data.menu.0.items.0.is_drink", true).
		AssertJSONPath("data.menu.0.items.0.image_url", nil).
		AssertJSONPath("data.menu.1.name", "Food").
		AssertJSONCount("data.menu.1.items", 1)

	if strings.Contains(response.Body, "Pumpkin Latte") {
		t.Error("an item in an inactive category must not be listed")
	}
}

func TestStoreFallsBackToDefaultsBeforeAProfileExists(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/customer/store").AssertOK().
		AssertJSONPath("data.name", "Our restaurant").
		AssertJSONPath("data.brand_color", "#173e31").
		AssertJSONPath("data.open_now", false).
		AssertJSONPath("data.status_text", nil).
		AssertJSONPath("data.bookings_enabled", false).
		AssertJSONPath("data.halal.label", nil).
		AssertJSONCount("data.hours", 7)
}

func TestLogoIsPublicOnlyWhenOneWasUploaded(t *testing.T) {
	client := storefrontClient(t)

	client.Get("/api/v1/customer/store/logo").AssertNotFound()
}

func TestServesTheUploadedLogoPubliclyWithCacheHeaders(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	createBusiness(t, client, func(business *models.BusinessProfile) {
		path := "business-logos/logo.png"
		business.LogoPath = &path
	})
	if err := storage.Use("local").Put(client.Context(), "business-logos/logo.png", []byte("png-bytes")); err != nil {
		t.Fatal(err)
	}

	sum := sha1.Sum([]byte("business-logos/logo.png"))
	client.GetJSON("/api/v1/customer/store").
		AssertJSONPath("data.logo_url", "/api/v1/customer/store/logo?v="+hex.EncodeToString(sum[:]))

	client.Get("/api/v1/customer/store/logo").AssertOK().
		AssertHeader("Cache-Control", "public, max-age=3600").
		AssertHeader("X-Content-Type-Options", "nosniff")
}
