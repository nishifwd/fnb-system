// Package onlinepayments lets a guest pay their own order through Billplz instead of at the counter.
package onlinepayments

import (
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/billplz"
	"app/models"
	"app/ordering"
	"app/services"
	"app/support"
)

type PayNow struct {
	Name    string `json:"name"`
	Contact string `json:"contact"`
}

func (f *PayNow) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Contact, rule.Required, rule.Max(100), rule.Regex(`^(\S+@\S+\.\S+|\+?[0-9][0-9 -]{7,14}[0-9])$`)),
	)
}

// Return carries the fields Billplz put on the guest's return address.
type Return struct {
	Params map[string]string `json:"params"`
}

// Store raises (or reuses) a Billplz bill for the order and sends back its payment page.
func Store(r *web.Request) *web.Response {
	cfg := services.From(r).Billplz
	if !cfg.Enabled() {
		return web.Abortf(http.StatusNotFound, "Online payment is not available.")
	}
	order, err := guestOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[PayNow]()
	if err != nil {
		return web.Fail(err)
	}
	if order.PaidAt != nil {
		return web.Abortf(http.StatusConflict, "This order is already paid.")
	}

	bill, err := billing.PreviewCurrent(r, order, 0)
	if err != nil {
		return web.Fail(err)
	}
	cents := ordering.Cents(*bill.GrandTotal)
	if cents <= 0 {
		return web.Abortf(http.StatusUnprocessableEntity, "There is nothing to pay.")
	}

	open, err := model.Query[models.OnlinePayment]().
		WhereEq("order_id", order.ID).WhereEq("status", "due").WhereEq("amount_cents", cents).First(r)
	if err == nil {
		return support.Data(map[string]string{"url": open.URL})
	}
	if !db.IsNotFound(err) {
		return web.Fail(err)
	}

	created, err := billplz.Create(r, cfg, billplz.NewBill{
		Name: form.Name, Contact: normalizeContact(form.Contact), Cents: cents,
		Description: "Order #" + r.PathValue("orderKey")[:8], Reference: bill.Number,
		CallbackURL: cfg.PublicURL + "/api/v1/billplz/callback",
		RedirectURL: cfg.PublicURL + "/order/" + r.PathValue("token") + "?order=" + r.PathValue("orderKey"),
	})
	if err != nil {
		return web.Abortf(http.StatusBadGateway, "Online payment is unavailable right now. Please pay at the counter.")
	}
	row := models.OnlinePayment{OrderID: order.ID, BillID: created.ID, URL: created.URL, AmountCents: cents}
	if err := model.Create(r, &row); err != nil {
		return web.Fail(err)
	}

	return support.Data(map[string]string{"url": created.URL})
}

// Confirm runs when the guest comes back from Billplz. The return address is signed, and the bill is
// then read from Billplz itself, so a paid order shows up even if the callback has not arrived yet.
func Confirm(r *web.Request) *web.Response {
	cfg := services.From(r).Billplz
	if !cfg.Enabled() {
		return web.Abortf(http.StatusNotFound, "Online payment is not available.")
	}
	order, err := guestOrder(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Return]()
	if err != nil {
		return web.Fail(err)
	}
	if !billplz.Valid(cfg.XSignatureKey, form.Params) {
		return web.Abortf(http.StatusForbidden, "That payment confirmation could not be verified.")
	}

	payment, err := model.Query[models.OnlinePayment]().
		WhereEq("order_id", order.ID).WhereEq("bill_id", form.Params["billplz[id]"]).First(r)
	if err != nil {
		return web.Fail(err)
	}
	bill, err := billplz.Fetch(r, cfg, payment.BillID)
	if err != nil {
		return web.Abortf(http.StatusBadGateway, "We could not check the payment yet. It will appear here shortly.")
	}
	if bill.Paid {
		if err := billplz.Settle(r, payment, bill.PaidAmount); err != nil {
			return web.Fail(err)
		}
	}

	return web.NoContent()
}

// guestOrder finds the order named in the address, but only on the table whose QR token is in it.
func guestOrder(r *web.Request) (models.Order, error) {
	table, err := ordering.CustomerTable(r, r.PathValue("token"))
	if err != nil {
		return models.Order{}, err
	}

	return ordering.GuestOrder(r, table.ID, r.PathValue("orderKey"))
}

var spaces = regexp.MustCompile(`[ -]`)

// Billplz wants a mobile number as +60…, with no spaces or dashes; an email is passed through.
func normalizeContact(contact string) string {
	if strings.Contains(contact, "@") {
		return contact
	}
	number := spaces.ReplaceAllString(contact, "")
	switch {
	case strings.HasPrefix(number, "+"):
		return number
	case strings.HasPrefix(number, "0"):
		return "+6" + number
	default:
		return "+" + number
	}
}
