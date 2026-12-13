package service_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

func TestPaymentCalculatesChargesAndPreservesReceiptDetails(t *testing.T) {
	client := newClient(t)
	business := client.Create(factories.ServiceBusiness, func(business *models.BusinessProfile) {
		business.Name = "Kopi Corner"
		business.ServiceChargeRate = numeric.MustParse("10.00")
		business.TaxRate = numeric.MustParse("6.00")
	})
	order := newOrder(client, "25.00", func(order *models.Order) { order.Status = models.OrderServed })
	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	staff := client.ActingAs(&waiter)

	staff.GetJSON(billingURL(order.ID, "?discount_amount=5.00")).AssertOK().
		AssertJSONPath("data.bill.subtotal", "25.00").
		AssertJSONPath("data.bill.discount_amount", "5.00").
		AssertJSONPath("data.bill.service_charge_rate", "10.00").
		AssertJSONPath("data.bill.service_charge_amount", "2.00").
		AssertJSONPath("data.bill.tax_amount", "1.32").
		AssertJSONPath("data.bill.grand_total", "23.32").
		AssertJSONPath("data.bill.paid_at", nil).
		AssertJSONPath("data.order.id", order.ID)

	staff.PostJSON(billingURL(order.ID, "/payment"), map[string]any{
		"payment_method": "card", "discount_amount": "5.00", "expected_grand_total": "23.32",
		"confirmed_payment": true, "payment_reference": "TERM-123",
	}).AssertOK().
		AssertJSONPath("data.bill.number", fmt.Sprintf("R-%06d", order.ID)).
		AssertJSONPath("data.bill.grand_total", "23.32").
		AssertJSONPath("data.bill.payment_method", "card").
		AssertJSONPath("data.bill.payment_reference", "TERM-123").
		AssertJSONPath("data.bill.business.name", "Kopi Corner").
		AssertJSONPath("data.order.payment_method", "card").
		AssertJSONPath("data.order.grand_total", "23.32").
		AssertJSONPathWhere("data.bill.paid_at", func(at string) bool { return len(at) == 25 && at[19:] == "+00:00" })
	client.AssertDatabaseHas("orders", db.Values{"id": order.ID, "payment_verified_by": waiter.ID})

	staff.PostJSON(billingURL(order.ID, "/payment"), map[string]any{
		"payment_method": "cash", "discount_amount": "0", "expected_grand_total": "23.32",
	}).AssertConflict()

	update(t, client, &business, db.Values{
		"name": "New Name", "currency": "USD", "service_charge_rate": numeric.FromInt(20), "tax_rate": numeric.FromInt(0),
	})
	staff.GetJSON(billingURL(order.ID, "")).AssertOK().
		AssertJSONPath("data.bill.business.name", "Kopi Corner").
		AssertJSONPath("data.bill.currency", "MYR").
		AssertJSONPath("data.bill.destination", "Table "+fetch[models.DiningTable](t, client, *order.DiningTableID).Label).
		AssertJSONPath("data.bill.service_charge_rate", "10.00").
		AssertJSONPath("data.bill.tax_rate", "6.00").
		AssertJSONPath("data.bill.grand_total", "23.32").
		AssertJSONPath("data.bill.payment_qr_available", false)

	staff.GetJSON("/api/v1/billing/orders?filter=paid").AssertOK().
		AssertJSONPath("data.orders.0.id", order.ID).
		AssertJSONPath("data.orders.0.grand_total", "23.32")
}

func TestBillingRejectsInvalidDiscountAndKitchenAccess(t *testing.T) {
	client := newClient(t)
	order := newOrder(client, "8.50")
	payment := func(values map[string]any) map[string]any {
		body := map[string]any{"payment_method": "cash", "discount_amount": "0", "expected_grand_total": "8.50"}
		for key, value := range values {
			body[key] = value
		}

		return body
	}

	client.GetJSON("/api/v1/billing/orders").AssertUnauthorized()
	kitchen := actingAs(client, models.RoleKitchen)
	kitchen.GetJSON("/api/v1/billing/orders").AssertForbidden()
	kitchen.GetJSON(billingURL(order.ID, "")).AssertForbidden()
	kitchen.PostJSON(billingURL(order.ID, "/payment"), payment(nil)).AssertForbidden()

	staff := actingAs(client, models.RoleWaiter)
	staff.PostJSON(billingURL(order.ID, "/payment"), payment(map[string]any{"payment_method": "bitcoin"})).
		AssertUnprocessable().AssertInvalid("payment_method")
	staff.PostJSON(billingURL(order.ID, "/payment"), payment(map[string]any{"discount_amount": "8.51", "expected_grand_total": "0"})).
		AssertUnprocessable().AssertInvalid("discount_amount").
		AssertJSONPath("errors.discount_amount.0", "Discount cannot exceed the order subtotal.")
	staff.PostJSON(billingURL(order.ID, "/payment"), payment(map[string]any{"discount_amount": "0.001"})).
		AssertUnprocessable().AssertInvalid("discount_amount")
	staff.PostJSON(billingURL(order.ID, "/payment"), payment(map[string]any{"discount_amount": -1})).
		AssertUnprocessable().AssertInvalid("discount_amount")
	staff.PostJSON(billingURL(order.ID, "/payment"), payment(map[string]any{"confirmed_payment": true})).
		AssertUnprocessable().AssertInvalid("confirmed_payment")
	staff.PostJSON(billingURL(order.ID, "/payment"), payment(map[string]any{"payment_reference": string(make([]byte, 101))})).
		AssertUnprocessable()
	staff.GetJSON(billingURL(order.ID, "?discount_amount=nope")).AssertUnprocessable().AssertInvalid("discount_amount")
	staff.GetJSON(billingURL(order.ID, "?discount_amount=9")).AssertUnprocessable().AssertInvalid("discount_amount")
	staff.GetJSON(billingURL(order.ID+1000, "")).AssertNotFound()
	staff.GetJSON("/api/v1/billing/orders?filter=refunded").AssertUnprocessable().AssertInvalid("filter")
	staff.GetJSON("/api/v1/billing/orders?page=0").AssertUnprocessable().AssertInvalid("page")

	if fetch[models.Order](t, client, order.ID).PaidAt != nil {
		t.Fatal("no rejected payment may mark the order paid")
	}
}

func TestPaymentRequiresStaffToConfirmTheCurrentTotal(t *testing.T) {
	client := newClient(t)
	business := client.Create(factories.ServiceBusiness)
	order := newOrder(client, "20.00")
	staff := actingAs(client, models.RoleWaiter)

	staff.GetJSON(billingURL(order.ID, "")).AssertOK().AssertJSONPath("data.bill.grand_total", "20.00")
	update(t, client, &business, db.Values{"service_charge_rate": numeric.MustParse("10.00")})

	payment := map[string]any{"payment_method": "cash", "discount_amount": "0"}
	staff.PostJSON(billingURL(order.ID, "/payment"), payment).AssertUnprocessable().AssertInvalid("expected_grand_total")
	staff.PostJSON(billingURL(order.ID, "/payment"), map[string]any{
		"payment_method": "cash", "discount_amount": "0", "expected_grand_total": "20.00",
	}).AssertConflict().AssertJSONPath("message", "The bill total changed. Review the updated amount before recording payment.")
	if fetch[models.Order](t, client, order.ID).PaidAt != nil {
		t.Fatal("the order must stay unpaid")
	}

	staff.GetJSON(billingURL(order.ID, "")).AssertOK().AssertJSONPath("data.bill.grand_total", "22.00")
	staff.PostJSON(billingURL(order.ID, "/payment"), map[string]any{
		"payment_method": "cash", "discount_amount": "0", "expected_grand_total": "22.00",
	}).AssertOK().AssertJSONPath("data.bill.grand_total", "22.00")
}

func TestCompletedUnpaidOrdersRemainInHistory(t *testing.T) {
	client := newClient(t)
	order := newOrder(client, "12.00", func(order *models.Order) { order.Status = models.OrderServed })
	manager := actingAs(client, models.RoleManager)

	manager.GetJSON("/api/v1/orders").AssertOK().AssertJSONCount("data", 0)
	manager.GetJSON("/api/v1/billing/orders?filter=unpaid").AssertOK().
		AssertJSONPath("data.orders.0.id", order.ID).
		AssertJSONPath("data.orders.0.grand_total", nil).
		AssertJSONPath("data.total", 1).
		AssertJSONPath("data.page", 1).
		AssertJSONPath("data.pages", 1)
	manager.GetJSON("/api/v1/billing/orders?filter=paid").AssertOK().
		AssertJSONCount("data.orders", 0).
		AssertJSONPath("data.total", 0).
		AssertJSONPath("data.pages", 1)
}

func TestBillingHistoryIsPaged(t *testing.T) {
	client := newClient(t)
	for range 21 {
		newOrder(client, "1.00")
	}
	manager := actingAs(client, models.RoleManager)

	manager.GetJSON("/api/v1/billing/orders").AssertOK().
		AssertJSONCount("data.orders", 20).AssertJSONPath("data.pages", 2).AssertJSONPath("data.total", 21)
	manager.GetJSON("/api/v1/billing/orders?page=2").AssertOK().
		AssertJSONCount("data.orders", 1).AssertJSONPath("data.page", 2)
}

func TestQrPaymentRequiresManualConfirmation(t *testing.T) {
	client := newClient(t)
	business := client.Create(factories.ServiceBusiness)
	order := newOrder(client, "12.00")
	staff := actingAs(client, models.RoleManager)

	update(t, client, &business, db.Values{"payment_qr_path": "payment-qr/merchant.png"})
	staff.GetJSON(billingURL(order.ID, "")).AssertOK().AssertJSONPath("data.bill.payment_qr_available", true)

	staff.PostJSON(billingURL(order.ID, "/payment"), map[string]any{
		"payment_method": "qr", "discount_amount": "0", "expected_grand_total": "12.00",
	}).AssertUnprocessable().AssertInvalid("confirmed_payment")
	staff.PostJSON(billingURL(order.ID, "/payment"), map[string]any{
		"payment_method": "qr", "discount_amount": "0", "expected_grand_total": "12.00",
		"confirmed_payment": true, "payment_reference": "QR-987",
	}).AssertOK().
		AssertJSONPath("data.bill.payment_method", "qr").
		AssertJSONPath("data.bill.payment_reference", "QR-987").
		AssertJSONPath("data.bill.payment_qr_available", false)
}

func TestOrderKeepsItsCurrencyWhenBusinessCurrencyChangesBeforeCheckout(t *testing.T) {
	client := newClient(t)
	business := client.Create(factories.ServiceBusiness, func(business *models.BusinessProfile) {
		business.Currency = "USD"
		business.ServiceMode = models.Takeaway
	})
	item := newItem(client, "12.00")
	staff := actingAs(client, models.RoleWaiter)

	order := staff.PostJSON("/api/v1/orders", map[string]any{
		"order_type": models.Takeaway, "items": []map[string]any{{"menu_item_id": item.ID, "quantity": 1}},
	}).AssertCreated().AssertJSONPath("data.currency", "USD").JSON[resource[created]]().Data

	update(t, client, &business, db.Values{"currency": "MYR"})
	staff.GetJSON(billingURL(order.ID, "")).AssertOK().
		AssertJSONPath("data.bill.currency", "USD").
		AssertJSONPath("data.bill.destination", "Takeaway")
}

func TestPaymentWithoutABusinessProfileUsesDefaults(t *testing.T) {
	client := newClient(t)
	order := newOrder(client, "10.00", func(order *models.Order) {
		order.OrderType = models.Takeaway
		order.PickupName = new("Amina")
	})

	actingAs(client, models.RoleOwner).GetJSON(billingURL(order.ID, "")).AssertOK().
		AssertJSONPath("data.bill.business.name", "F&B System").
		AssertJSONPath("data.bill.business.phone", nil).
		AssertJSONPath("data.bill.destination", "Takeaway · Amina").
		AssertJSONPath("data.bill.service_charge_rate", "0.00").
		AssertJSONPath("data.bill.tax_rate", "0.00").
		AssertJSONPath("data.bill.grand_total", "10.00")
}
