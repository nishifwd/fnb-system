package service_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func visitURL(tableID int64) string {
	return fmt.Sprintf("/api/v1/tables/%d/visit", tableID)
}

func customerOrder(client *laraveltest.Client, table models.DiningTable, itemID int64) int64 {
	return client.PostJSON(customerBase(table)+"/orders", map[string]any{
		"order_key": orderKey(), "expected_total": "10.00",
		"items": []map[string]any{{"menu_item_id": itemID, "quantity": 1}},
	}).AssertCreated().JSON[resource[created]]().Data.ID
}

func TestFriendsOrderSeparatelyAndTheSameQrOpensForTheNextSeating(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	item := newItem(client, "10.00")
	staff := actingAs(client, models.RoleWaiter)
	kitchen := actingAs(client, models.RoleKitchen)
	orders := customerBase(table) + "/orders"
	payload := map[string]any{
		"order_key": orderKey(), "expected_total": "10.00", "items": []map[string]any{{"menu_item_id": item.ID, "quantity": 1}},
	}
	client.PostJSON(orders, payload).AssertUnprocessable().AssertInvalid("table")

	firstVisit := staff.PostJSON(visitURL(table.ID), nil).AssertOK().
		AssertJSONPath("data.table_id", table.ID).JSON[resource[created]]().Data
	staff.PostJSON(visitURL(table.ID), nil).AssertOK().AssertJSONPath("data.id", firstVisit.ID)
	first := customerOrder(client, table, item.ID)
	second := customerOrder(client, table, item.ID)
	if first == second {
		t.Fatal("each guest order should be a separate order")
	}
	for _, id := range []int64{first, second} {
		client.AssertDatabaseHas("orders", map[string]any{"id": id, "table_visit_id": firstVisit.ID})
	}
	staff.DeleteJSON(visitURL(table.ID)).AssertConflict().
		AssertJSONPath("message", "Record payment for every order at this table before clearing it.")
	staff.GetJSON("/api/v1/service/catalog").AssertOK().AssertJSONPath("data.tables.0.visit.paid", false)

	for _, id := range []int64{first, second} {
		bill := staff.GetJSON(billingURL(id, "")).AssertOK().JSON[resource[struct {
			Bill struct {
				GrandTotal string `json:"grand_total"`
			} `json:"bill"`
		}]]().Data.Bill
		staff.PostJSON(billingURL(id, "/payment"), map[string]any{
			"payment_method": "cash", "discount_amount": "0", "expected_grand_total": bill.GrandTotal,
		}).AssertOK()
	}
	if fetch[models.DiningTable](t, client, table.ID).ActiveVisitID == nil {
		t.Fatal("the table should stay seated until every order is served")
	}
	// Paid but not yet served: still seated, and staff can see it no longer owes money.
	staff.GetJSON("/api/v1/service/catalog").AssertOK().
		AssertJSONPath("data.tables.0.visit.id", firstVisit.ID).
		AssertJSONPath("data.tables.0.visit.paid", true)

	for _, id := range []int64{first, second} {
		kitchen.PatchJSON(orderURL(id, "/status"), map[string]any{"status": models.OrderPreparing}).AssertOK()
		kitchen.PatchJSON(orderURL(id, "/status"), map[string]any{"status": models.OrderReady}).AssertOK()
		staff.PatchJSON(orderURL(id, "/status"), map[string]any{"status": models.OrderServed}).AssertOK()
	}
	if fetch[models.DiningTable](t, client, table.ID).ActiveVisitID != nil {
		t.Fatal("the table should be free once everything is paid and served")
	}
	if fetch[models.TableVisit](t, client, firstVisit.ID).ClosedAt == nil {
		t.Fatal("the visit should be closed")
	}
	client.PostJSON(orders, map[string]any{
		"order_key": orderKey(), "expected_total": "10.00", "items": []map[string]any{{"menu_item_id": item.ID, "quantity": 1}},
	}).AssertUnprocessable().AssertInvalid("table")

	next := staff.PostJSON(visitURL(table.ID), nil).AssertOK().JSON[resource[created]]().Data
	if next.ID == firstVisit.ID {
		t.Fatal("a new seating should open a new visit")
	}
	customerOrder(client, table, item.ID)
}

func TestUnpaidOrdersCanBeCombinedInOneVerifiedTablePayment(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	item := newItem(client, "10.00")
	staff := actingAs(client, models.RoleWaiter)
	visit := staff.PostJSON(visitURL(table.ID), nil).AssertOK().JSON[resource[created]]().Data
	first := customerOrder(client, table, item.ID)
	second := customerOrder(client, table, item.ID)
	billURL := fmt.Sprintf("/api/v1/table-visits/%d", visit.ID)

	bill := staff.GetJSON(billURL+"/bill?discount_amount=2").AssertOK().
		AssertJSONPath("data.subtotal", "20.00").
		AssertJSONPath("data.discount_amount", "2.00").
		AssertJSONPath("data.number", fmt.Sprintf("T-%06d", visit.ID)).
		AssertJSONPath("data.table_label", table.Label).
		AssertJSONCount("data.orders", 2).
		AssertJSONPath("data.orders.0.order.id", first).
		AssertJSONPath("data.orders.1.bill.discount_amount", "1.00").
		JSON[resource[struct {
		GrandTotal string `json:"grand_total"`
	}]]().Data
	staff.GetJSON(billURL + "/bill?discount_amount=abc").AssertUnprocessable().AssertInvalid("discount_amount")
	staff.GetJSON(billURL + "/bill?discount_amount=0.001").AssertUnprocessable().AssertInvalid("discount_amount")
	staff.GetJSON(billURL+"/bill?discount_amount=21").AssertUnprocessable().
		AssertJSONPath("errors.discount_amount.0", "Discount cannot exceed the table subtotal.")

	payment := map[string]any{"payment_method": "card", "discount_amount": "2", "expected_grand_total": bill.GrandTotal}
	staff.PostJSON(billURL+"/payment", payment).AssertUnprocessable().AssertInvalid("confirmed_payment")
	staff.PostJSON(billURL+"/payment", map[string]any{
		"payment_method": "card", "discount_amount": "2", "expected_grand_total": "0", "confirmed_payment": true,
	}).AssertConflict().AssertJSONPath("message", "The table bill changed. Review the updated amount before recording payment.")
	staff.PostJSON(billURL+"/payment", map[string]any{
		"payment_method": "card", "discount_amount": "2", "expected_grand_total": bill.GrandTotal,
		"confirmed_payment": true, "payment_reference": "terminal-42",
	}).AssertOK().
		AssertJSONPath("data.grand_total", bill.GrandTotal).
		AssertJSONPath("data.payment_method", "card").
		AssertJSONPath("data.payment_reference", "terminal-42").
		AssertJSONPathWhere("data.paid_at", func(at string) bool { return len(at) == 25 })

	var discounts numeric.Decimal
	for _, id := range []int64{first, second} {
		client.AssertDatabaseHas("orders", map[string]any{"id": id, "payment_method": "card", "payment_reference": "terminal-42"})
		discounts = discounts.Add(fetch[models.Order](t, client, id).DiscountAmount)
	}
	if !discounts.Equal(numeric.MustParse("2.00")) {
		t.Errorf("discounts add up to %s, want 2.00", discounts)
	}
	staff.GetJSON(billURL + "/bill").AssertConflict()
	staff.DeleteJSON(visitURL(table.ID)).AssertNoContent()
	if fetch[models.DiningTable](t, client, table.ID).ActiveVisitID != nil {
		t.Fatal("clearing the table should end the visit")
	}
	staff.DeleteJSON(visitURL(table.ID)).AssertNotFound()
}

func TestTableCheckoutExcludesAnOrderAlreadyPaidSeparately(t *testing.T) {
	client := newClient(t)
	table := newTable(client)
	item := newItem(client, "10.00")
	staff := actingAs(client, models.RoleWaiter)
	visit := staff.PostJSON(visitURL(table.ID), nil).AssertOK().JSON[resource[created]]().Data
	first := customerOrder(client, table, item.ID)
	second := customerOrder(client, table, item.ID)

	staff.PostJSON(billingURL(first, "/payment"), map[string]any{
		"payment_method": "cash", "discount_amount": "0", "expected_grand_total": "10.00",
	}).AssertOK()
	staff.GetJSON(fmt.Sprintf("/api/v1/table-visits/%d/bill", visit.ID)).AssertOK().
		AssertJSONPath("data.subtotal", "10.00").
		AssertJSONCount("data.orders", 1).
		AssertJSONPath("data.orders.0.order.id", second)
	staff.DeleteJSON(visitURL(table.ID)).AssertConflict()
}

func TestTableVisitRoutesAreForOrderTakingStaff(t *testing.T) {
	client := newClient(t)
	table := newTable(client)

	client.PostJSON(visitURL(table.ID), nil).AssertUnauthorized()
	actingAs(client, models.RoleKitchen).PostJSON(visitURL(table.ID), nil).AssertForbidden()
	actingAs(client, models.RoleWaiter).PostJSON(visitURL(table.ID+1000), nil).AssertNotFound()

	var visits int
	visits, err := model.Query[models.TableVisit]().Count(client.Context())
	if err != nil || visits != 0 {
		t.Fatalf("no visit should have been opened: %d, %v", visits, err)
	}
}
