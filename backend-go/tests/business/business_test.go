package business_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"math/rand/v2"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func jpegFile(t *testing.T, field, name string) webtest.File {
	t.Helper()

	var content bytes.Buffer
	if err := jpeg.Encode(&content, image.NewRGBA(image.Rect(0, 0, 40, 40)), nil); err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: field, Name: name, Content: content.Bytes()}
}

func noisyImage(t *testing.T, field, name string) webtest.File {
	t.Helper()

	canvas := image.NewRGBA(image.Rect(0, 0, 900, 900))
	random := rand.New(rand.NewPCG(1, 2))
	for i := range canvas.Pix {
		canvas.Pix[i] = byte(random.UintN(256))
	}

	var content bytes.Buffer
	if err := png.Encode(&content, canvas); err != nil {
		t.Fatal(err)
	}
	if content.Len() <= 2048*1024 {
		t.Fatalf("the image is only %d bytes", content.Len())
	}

	return webtest.File{Field: field, Name: name, Content: content.Bytes()}
}

func TestStaffSeeBrandingAndManagersCanChangeNameAndColor(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/business/branding").AssertUnauthorized()

	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	client.ActingAs(&waiter).GetJSON("/api/v1/business/branding").AssertOK().
		AssertJSONPath("data.name", "F&B System").
		AssertJSONPath("data.brand_color", "#173e31").
		AssertJSONPath("data.logo_version", nil)

	profile := client.Create(factories.BusinessProfile)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	as := client.ActingAs(&manager)

	as.PutJSON("/api/v1/business", map[string]any{
		"name": "Kopi Corner", "phone": nil, "address": nil,
		"currency": "MYR", "service_mode": "both", "brand_color": "#2244AA",
	}).AssertOK().AssertJSONPath("data.brand_color", "#2244AA")

	as.GetJSON("/api/v1/business/branding").AssertOK().
		AssertJSONPath("data.name", "Kopi Corner").
		AssertJSONPath("data.brand_color", "#2244AA")

	count, err := models.FindBusinessProfile(client.Context())
	if err != nil || count == nil || count.ID != profile.ID {
		t.Fatalf("the profile was not updated in place: %v %v", count, err)
	}

	as.PutJSON("/api/v1/business", map[string]any{
		"name": "Kopi Corner", "currency": "MYR", "service_mode": "both", "brand_color": "red",
	}).AssertUnprocessable().AssertInvalid("brand_color")
}

func TestLogoUploadReplacementAndRemovalKeepFilesPrivate(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	client.Create(factories.BusinessProfile)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	asManager := client.ActingAs(&manager).WithHeader("Accept", "application/json")
	asWaiter := client.ActingAs(&waiter).WithHeader("Accept", "application/json")

	asWaiter.Get("/api/v1/business/logo").AssertNotFound()
	asWaiter.Upload("/api/v1/business/logo", nil, webtest.FakeImage("logo", "logo.png", 20, 20)).AssertForbidden()

	asManager.Upload("/api/v1/business/logo", nil, webtest.FakeImage("logo", "logo.png", 20, 20)).
		AssertOK().AssertJSONPath("data.has_logo", true)

	first, err := models.FindBusinessProfile(client.Context())
	if err != nil || first == nil || first.LogoPath == nil {
		t.Fatalf("the logo path was not saved: %v %v", first, err)
	}
	firstPath := *first.LogoPath
	client.Disk("local").AssertExists(firstPath)
	firstVersion := asManager.GetJSON("/api/v1/business/branding").JSON[versionBody]().Data.LogoVersion

	asManager.Upload("/api/v1/business/logo", nil, jpegFile(t, "logo", "new-logo.jpg")).AssertOK()
	client.Disk("local").AssertMissing(firstPath)
	secondVersion := asManager.GetJSON("/api/v1/business/branding").JSON[versionBody]().Data.LogoVersion
	if firstVersion == "" || secondVersion == "" || firstVersion == secondVersion {
		t.Errorf("the logo version did not change: %q then %q", firstVersion, secondVersion)
	}

	asWaiter.Get("/api/v1/business/logo").AssertOK().
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeaderContains("Cache-Control", "no-store").
		AssertHeaderContains("Cache-Control", "private")

	asManager.DeleteJSON("/api/v1/business/logo", nil).AssertNoContent()
	asManager.GetJSON("/api/v1/business/branding").AssertJSONPath("data.logo_version", nil)
	for path, err := range client.Disk("local").Files(client.Context(), "business-logos") {
		t.Errorf("the logo file %s was not removed (%v)", path, err)
	}

	asManager.Get("/api/v1/business/logo").AssertNotFound()
}

type versionBody struct {
	Data struct {
		LogoVersion string `json:"logo_version"`
	} `json:"data"`
}

func TestLogoMustBeAnAllowedImage(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	client.Create(factories.BusinessProfile)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	as := client.ActingAs(&manager).WithHeader("Accept", "application/json")

	as.Upload("/api/v1/business/logo", nil).AssertUnprocessable().AssertInvalid("logo")
	as.Upload("/api/v1/business/logo", nil, webtest.FakeFile("logo", "logo.png", 10)).AssertUnprocessable().AssertInvalid("logo")
	as.Upload("/api/v1/business/logo", nil, noisyImage(t, "logo", "huge.png")).AssertUnprocessable().AssertInvalid("logo")
}

func TestPaymentQrIsPrivateToOrderTakers(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	client.Create(factories.BusinessProfile)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	kitchen := client.Create(factories.User, factories.Role(models.RoleKitchen))
	asManager := client.ActingAs(&manager).WithHeader("Accept", "application/json")
	asWaiter := client.ActingAs(&waiter).WithHeader("Accept", "application/json")
	asKitchen := client.ActingAs(&kitchen).WithHeader("Accept", "application/json")

	client.GetJSON("/api/v1/business/payment-qr").AssertUnauthorized()
	asWaiter.Get("/api/v1/business/payment-qr").AssertNotFound()
	asWaiter.Upload("/api/v1/business/payment-qr", nil, webtest.FakeImage("qr", "qr.png", 20, 20)).AssertForbidden()

	asManager.Upload("/api/v1/business/payment-qr", nil, webtest.FakeImage("logo", "qr.png", 20, 20)).
		AssertUnprocessable().AssertInvalid("qr")
	asManager.Upload("/api/v1/business/payment-qr", nil, webtest.FakeImage("qr", "qr.png", 20, 20)).
		AssertOK().AssertJSONPath("data.has_payment_qr", true)

	first, err := models.FindBusinessProfile(client.Context())
	if err != nil || first == nil || first.PaymentQRPath == nil {
		t.Fatalf("the payment QR path was not saved: %v %v", first, err)
	}
	firstPath := *first.PaymentQRPath
	client.Disk("local").AssertExists(firstPath)

	asWaiter.Get("/api/v1/business/payment-qr").AssertOK().
		AssertHeader("X-Content-Type-Options", "nosniff").
		AssertHeaderContains("Cache-Control", "no-store")
	asKitchen.Get("/api/v1/business/payment-qr").AssertForbidden()

	asManager.Upload("/api/v1/business/payment-qr", nil, jpegFile(t, "qr", "new-qr.jpg")).AssertOK()
	client.Disk("local").AssertMissing(firstPath)

	asManager.DeleteJSON("/api/v1/business/payment-qr", nil).AssertNoContent()
	asManager.GetJSON("/api/v1/business").AssertJSONPath("data.has_payment_qr", false)
	asWaiter.Get("/api/v1/business/payment-qr").AssertNotFound()
}

func TestBusinessProfileCanBeSavedAndRead(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	as := client.ActingAs(&owner)

	as.GetJSON("/api/v1/business").AssertOK().AssertJSONPath("data", nil)

	as.PutJSON("/api/v1/business", map[string]any{
		"name":         "Kopi Corner",
		"phone":        "03-1234 5678",
		"address":      "Kuala Lumpur",
		"currency":     "MYR",
		"service_mode": "both",
	}).AssertCreated().
		AssertJSONPath("data.name", "Kopi Corner").
		AssertJSONPath("data.id", 1).
		AssertJSONPath("data.service_charge_rate", "0.00").
		AssertJSONPath("data.brand_color", "#173e31").
		AssertJSONPath("data.timezone", "Asia/Kuala_Lumpur").
		AssertJSONPath("data.halal_status", "not_stated").
		AssertJSONPath("data.opening_hours", nil).
		AssertJSONPath("data.has_logo", false).
		AssertJSONPath("data.has_payment_qr", false)

	as.GetJSON("/api/v1/business").AssertOK().AssertJSONPath("data.currency", "MYR")

	as.PutJSON("/api/v1/business", map[string]any{"name": "", "currency": "invalid"}).
		AssertUnprocessable().AssertInvalid("name", "currency")
}

func businessBody(extra map[string]any) map[string]any {
	body := map[string]any{"name": "Kopi Corner", "currency": "MYR", "service_mode": "both"}
	for key, value := range extra {
		body[key] = value
	}
	return body
}

func TestRatesAndServiceModeAreValidatedAndFormatted(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	as := client.ActingAs(&owner)

	as.PutJSON("/api/v1/business", businessBody(map[string]any{"service_charge_rate": 10, "tax_rate": "6.5"})).AssertCreated().
		AssertJSONPath("data.service_charge_rate", "10.00").
		AssertJSONPath("data.tax_rate", "6.50")

	as.PutJSON("/api/v1/business", businessBody(map[string]any{"tax_rate": 101})).AssertUnprocessable().AssertInvalid("tax_rate")
	as.PutJSON("/api/v1/business", businessBody(map[string]any{"tax_rate": 6.123})).AssertUnprocessable().AssertInvalid("tax_rate")
	as.PutJSON("/api/v1/business", businessBody(map[string]any{"service_charge_rate": nil})).AssertUnprocessable().AssertInvalid("service_charge_rate")
	as.PutJSON("/api/v1/business", businessBody(map[string]any{"service_mode": "delivery"})).AssertUnprocessable().AssertInvalid("service_mode")
	as.PutJSON("/api/v1/business", businessBody(map[string]any{"currency": "myr"})).AssertUnprocessable().AssertInvalid("currency")

	as.GetJSON("/api/v1/business").AssertJSONPath("data.tax_rate", "6.50")
}

func TestOpeningHoursTimezoneAndHalalDetailsAreSaved(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	as := client.ActingAs(&owner)

	as.PutJSON("/api/v1/business", businessBody(map[string]any{
		"timezone":     "Asia/Singapore",
		"halal_status": "muslim_friendly",
		"halal_note":   "No pork",
		"about":        "A small cafe.",
		"opening_hours": map[string]any{
			"mon": map[string]any{"closed": false, "open": "09:00", "close": "18:00"},
			"tue": map[string]any{"closed": true, "open": "09:00", "close": "18:00"},
			"sun": map[string]any{"closed": true},
		},
	})).AssertCreated().
		AssertJSONPath("data.timezone", "Asia/Singapore").
		AssertJSONPath("data.halal_status", "muslim_friendly").
		AssertJSONPath("data.halal_note", "No pork").
		AssertJSONPath("data.about", "A small cafe.").
		AssertJSONPath("data.opening_hours.mon.open", "09:00").
		AssertJSONPath("data.opening_hours.mon.close", "18:00").
		AssertJSONPath("data.opening_hours.mon.closed", false).
		AssertJSONPath("data.opening_hours.tue.closed", true).
		AssertJSONPath("data.opening_hours.tue.open", nil).
		AssertJSONPath("data.opening_hours.wed.closed", true).
		AssertJSONCount("data.opening_hours", 7)

	as.PutJSON("/api/v1/business", businessBody(nil)).AssertOK().
		AssertJSONPath("data.timezone", "Asia/Singapore").
		AssertJSONPath("data.opening_hours.mon.open", "09:00").
		AssertJSONPath("data.halal_note", "No pork")

	as.PutJSON("/api/v1/business", businessBody(map[string]any{"opening_hours": nil, "halal_note": nil})).AssertOK().
		AssertJSONPath("data.opening_hours", nil).
		AssertJSONPath("data.halal_note", nil)
}

func TestOpeningHoursTimezoneAndHalalDetailsAreValidated(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	as := client.ActingAs(&owner)
	put := func(extra map[string]any) *webtest.Response {
		return as.PutJSON("/api/v1/business", businessBody(extra))
	}

	put(map[string]any{"timezone": "Mars/Olympus"}).AssertUnprocessable().AssertInvalid("timezone")
	put(map[string]any{"halal_status": "kosher"}).AssertUnprocessable().AssertInvalid("halal_status")
	put(map[string]any{"brand_color": nil}).AssertUnprocessable().AssertInvalid("brand_color")

	put(map[string]any{"opening_hours": map[string]any{"mon": map[string]any{"closed": false, "open": "18:00", "close": "09:00"}}}).
		AssertUnprocessable().
		AssertInvalid("opening_hours.mon").
		AssertInvalidMessage("opening_hours.mon", "Enter an opening time before the closing time")
	put(map[string]any{"opening_hours": map[string]any{"fri": map[string]any{"closed": false}}}).
		AssertUnprocessable().AssertInvalid("opening_hours.fri")
	put(map[string]any{"opening_hours": map[string]any{"mon": map[string]any{"closed": true, "open": "9am"}}}).
		AssertUnprocessable().AssertInvalid("opening_hours.mon.open")
	put(map[string]any{"opening_hours": map[string]any{"mon": map[string]any{"open": "09:00", "close": "17:00"}}}).
		AssertUnprocessable().AssertInvalid("opening_hours.mon.closed")
	put(map[string]any{"opening_hours": map[string]any{"holiday": map[string]any{"closed": true}}}).
		AssertUnprocessable().AssertInvalid("opening_hours")
}
