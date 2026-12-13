package service_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

func paidOrder(client *laraveltest.Client, grandTotal, method string, paidAt time.Time, mutate ...func(*models.Order)) models.Order {
	return newOrder(client, "1.00", func(order *models.Order) {
		order.GrandTotal = new(numeric.MustParse(grandTotal))
		order.PaymentMethod = &method
		order.PaidAt = &paidAt
		for _, change := range mutate {
			change(order)
		}
	})
}

func TestDashboardCountsRecordedPaymentsByCurrencyAndPaymentDate(t *testing.T) {
	client := newClient(t)
	client.Create(factories.ServiceBusiness, func(business *models.BusinessProfile) { business.Currency = "MYR" })
	now := client.Now()
	day := 24 * time.Hour
	paidOrder(client, "12.30", "cash", now.Add(-day))
	paidOrder(client, "8.20", "card", now.Add(-10*day))
	paidOrder(client, "5.00", "qr", now.Add(-40*day))
	paidOrder(client, "9.00", "cash", now, func(order *models.Order) { order.ReceiptCurrency = new("USD") })
	newOrder(client, "100.00")

	client.GetJSON("/api/v1/dashboard").AssertUnauthorized()
	actingAs(client, models.RoleWaiter).GetJSON("/api/v1/dashboard").AssertForbidden()

	actingAs(client, models.RoleManager).GetJSON("/api/v1/dashboard").AssertOK().
		AssertJSONCount("data.currencies", 2).
		AssertJSONPath("data.currencies.0.currency", "MYR").
		AssertJSONPath("data.currencies.0.total", "25.50").
		AssertJSONPath("data.currencies.0.last_7_days", "12.30").
		AssertJSONPath("data.currencies.0.last_30_days", "20.50").
		AssertJSONPath("data.currencies.0.paid_orders", 3).
		AssertJSONCount("data.currencies.0.methods", 3).
		AssertJSONPath("data.currencies.1.currency", "USD").
		AssertJSONPath("data.currencies.1.total", "9.00").
		AssertJSONPath("data.currencies.1.last_7_days", "9.00").
		AssertJSONPath("data.currencies.1.paid_orders", 1).
		AssertJSONFragment(map[string]any{"method": "card", "total": "8.20", "orders": 1})
}

func TestDashboardShowsZeroInBusinessCurrencyBeforeFirstPayment(t *testing.T) {
	client := newClient(t)
	client.Create(factories.ServiceBusiness, func(business *models.BusinessProfile) { business.Currency = "USD" })

	actingAs(client, models.RoleOwner).GetJSON("/api/v1/dashboard").AssertOK().
		AssertJSONPath("data.currencies.0.currency", "USD").
		AssertJSONPath("data.currencies.0.total", "0.00").
		AssertJSONPath("data.currencies.0.last_7_days", "0.00").
		AssertJSONPath("data.currencies.0.paid_orders", 0).
		AssertJSONCount("data.currencies.0.methods", 0)
}
