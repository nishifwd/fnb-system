package online_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/str"
	"go.laravel.com/webtest"

	"app/billplz"
	"app/database/factories"
	"app/models"
	"app/ordering"
	"app/tests"
)

const xKey = "test-x-signature-key"

type shop struct {
	client *laraveltest.Client
	fake   *httpclienttest.Fake
	table  models.DiningTable
	order  models.Order
	base   string // the guest's address for their order
	cents  int64
}

// newShop seats a table, lets a guest order, and fakes Billplz: new bills are "bill-1", and reading one says it is paid.
func newShop(t *testing.T, configured bool) *shop {
	t.Helper()
	env := map[string]string{}
	if configured {
		env = map[string]string{
			"BILLPLZ_API_KEY": "key", "BILLPLZ_COLLECTION_ID": "col", "BILLPLZ_X_SIGNATURE_KEY": xKey,
			"BILLPLZ_PUBLIC_URL": "https://shop.example.com",
		}
	}
	client := tests.New(t, laraveltest.Env(env))
	client.Create(factories.ServiceBusiness)
	table := client.Create(factories.ServiceTable)
	if _, err := ordering.OpenVisit(client.Context(), table.ID); err != nil {
		t.Fatal(err)
	}
	category := client.Create(factories.ServiceCategory)
	item := client.Create(factories.ServiceMenuItem, func(i *models.MenuItem) {
		i.MenuCategoryID = category.ID
		i.Price = numeric.MustParse("8.00")
	})

	s := &shop{client: client, table: table}
	key := str.UUID()
	s.base = "/api/v1/customer/tables/" + *table.QRToken + "/orders/" + key
	client.PostJSON("/api/v1/customer/tables/"+*table.QRToken+"/orders", map[string]any{
		"order_key": key, "expected_total": "16.00", "items": []map[string]any{{"menu_item_id": item.ID, "quantity": 2}},
	}).AssertCreated()
	s.order, _ = model.Query[models.Order]().WhereEq("public_order_key", key).First(client.Context())

	s.fake = httpclienttest.New(client).PreventStrayRequests().Respond("*billplz-sandbox.com/api/v3/bills*",
		httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			if req.Method == "POST" {
				return httpclienttest.JSON(map[string]any{"id": "bill-1", "url": "https://www.billplz-sandbox.com/bills/bill-1", "paid": false})
			}
			if req.Method == "GET" {
				return httpclienttest.JSON(map[string]any{"id": "bill-1", "paid": true, "paid_amount": s.cents})
			}
			return httpclienttest.Status(200)
		}))

	return s
}

func (s *shop) payNow() *webtest.Response {
	return s.client.PostJSON(s.base+"/pay-online", map[string]any{"name": "Aina", "contact": "012-345 6789"})
}

func (s *shop) bill() models.OnlinePayment {
	row, _ := model.Query[models.OnlinePayment]().First(s.client.Context())
	s.cents = row.AmountCents

	return row
}

func (s *shop) callback(fields map[string]string) *webtest.Response {
	fields["x_signature"] = ""
	delete(fields, "x_signature")
	form := url.Values{"x_signature": {billplz.Sign(xKey, fields)}}
	for name, value := range fields {
		form.Set(name, value)
	}

	return s.client.Post("/api/v1/billplz/callback", form)
}

func (s *shop) paidCallback(cents int64) *webtest.Response {
	return s.callback(map[string]string{"id": "bill-1", "paid": "true", "state": "paid", "paid_amount": strconv.FormatInt(cents, 10), "paid_at": "2026-12-11 10:00:00 +0800"})
}

func TestPayNowRaisesOneBillAndReusesItWhileUnpaid(t *testing.T) {
	s := newShop(t, true)

	s.client.GetJSON(s.base).AssertOK().AssertJSONPath("data.can_pay_online", true)
	s.payNow().AssertOK().AssertJSONPath("data.url", "https://www.billplz-sandbox.com/bills/bill-1")
	s.payNow().AssertOK().AssertJSONPath("data.url", "https://www.billplz-sandbox.com/bills/bill-1")

	s.fake.AssertSentCount(1)
	s.fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Data()["mobile"] == "+60123456789" && req.Data()["callback_url"] == "https://shop.example.com/api/v1/billplz/callback" &&
			req.Data()["amount"] == strconv.FormatInt(s.bill().AmountCents, 10)
	})
	s.client.AssertDatabaseCount("online_payments", 1)
}

func TestPayNowIsOffWithoutKeysAndRefusesOtherTables(t *testing.T) {
	off := newShop(t, false)
	off.client.GetJSON(off.base).AssertOK().AssertJSONPath("data.can_pay_online", false)
	off.payNow().AssertNotFound()

	on := newShop(t, true)
	other := on.client.Create(factories.ServiceTable)
	on.client.PostJSON("/api/v1/customer/tables/"+*other.QRToken+"/orders/"+*on.order.PublicOrderKey+"/pay-online", map[string]any{"name": "A", "contact": "a@b.my"}).AssertNotFound()
	on.client.AssertDatabaseCount("online_payments", 0)
}

func TestACorrectCallbackPaysTheOrderOnceAndGivesTheGuestAReceipt(t *testing.T) {
	s := newShop(t, true)
	s.payNow().AssertOK()
	cents := s.bill().AmountCents

	s.paidCallback(cents).AssertOK()
	s.paidCallback(cents).AssertOK() // Billplz repeats callbacks

	s.client.AssertDatabaseHas("orders", db.Values{"id": s.order.ID, "payment_method": "online", "payment_reference": "bill-1", "payment_verified_by": nil})
	s.client.AssertDatabaseHas("online_payments", db.Values{"bill_id": "bill-1", "status": "paid"})
	s.client.GetJSON(s.base).AssertOK().
		AssertJSONPath("data.can_pay_online", false).
		AssertJSONPath("data.receipt.bill.payment_method", "online")
}

func TestBadOrUnknownOrWrongAmountCallbacksDoNotPay(t *testing.T) {
	s := newShop(t, true)
	s.payNow().AssertOK()
	cents := s.bill().AmountCents

	s.client.Post("/api/v1/billplz/callback", url.Values{"id": {"bill-1"}, "paid": {"true"}, "paid_amount": {strconv.FormatInt(cents, 10)}, "x_signature": {"forged"}}).AssertForbidden()
	s.callback(map[string]string{"id": "nope", "paid": "true", "paid_amount": "100"}).AssertNotFound()
	s.paidCallback(cents - 1).AssertOK()

	s.client.AssertDatabaseHas("orders", db.Values{"id": s.order.ID, "paid_at": nil})
	s.client.AssertDatabaseHas("online_payments", db.Values{"bill_id": "bill-1", "status": "mismatch"})
}

func TestGuestReturnConfirmsThePaymentWithoutTheCallback(t *testing.T) {
	s := newShop(t, true)
	s.payNow().AssertOK()
	s.bill()

	params := map[string]string{"billplz[id]": "bill-1", "billplz[paid]": "true", "billplz[paid_at]": "2026-12-11 10:00:00 +0800"}
	s.client.PostJSON(s.base+"/pay-online/confirm", map[string]any{"params": params}).AssertForbidden() // unsigned

	params["billplz[x_signature]"] = billplz.Sign(xKey, params)
	s.client.PostJSON(s.base+"/pay-online/confirm", map[string]any{"params": params}).AssertNoContent()

	s.client.AssertDatabaseHas("orders", db.Values{"id": s.order.ID, "payment_method": "online"})
}

func TestCashAtTheCounterWithdrawsTheBillAndALatePaymentIsFlagged(t *testing.T) {
	s := newShop(t, true)
	s.payNow().AssertOK()
	cents := s.bill().AmountCents

	waiter := s.client.Create(factories.User, factories.Role(models.RoleWaiter))
	staff := s.client.ActingAs(&waiter)
	staff.PostJSON(fmt.Sprintf("/api/v1/billing/orders/%d/payment", s.order.ID), map[string]any{
		"payment_method": "cash", "discount_amount": "0", "expected_grand_total": fmt.Sprintf("%.2f", float64(cents)/100),
	}).AssertOK()
	s.fake.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == "DELETE" && req.URL == "https://www.billplz-sandbox.com/api/v3/bills/bill-1"
	})

	s.paidCallback(cents).AssertOK() // the guest paid online anyway
	s.client.AssertDatabaseHas("orders", db.Values{"id": s.order.ID, "payment_method": "cash"})
	s.client.AssertDatabaseHas("online_payments", db.Values{"bill_id": "bill-1", "status": "duplicate"})
	staff.GetJSON(fmt.Sprintf("/api/v1/billing/orders/%d", s.order.ID)).AssertOK().
		AssertJSONPathWhere("data.online_issue", func(text string) bool { return len(text) > 0 })
}
