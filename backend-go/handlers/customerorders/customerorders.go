package customerorders

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/ordering"
	"app/services"
	"app/support"
)

const customerSource = "customer_qr"

type StoreOrder struct {
	Note          *string         `json:"note"`
	OrderKey      string          `json:"order_key"`
	ExpectedTotal numeric.Decimal `json:"expected_total"`
	Items         []ordering.Item `json:"items"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Note, rule.Max(1000)),
		rule.Field(&f.OrderKey, rule.Required, rule.UUID),
		rule.Field(&f.ExpectedTotal, rule.Required, rule.Min(0), rule.Max(99999999.99), rule.DecimalBetween(0, 2)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(30)),
	)
}

type summary struct {
	ID       int64           `json:"id"`
	Status   string          `json:"status"`
	Total    numeric.Decimal `json:"total"`
	Currency string          `json:"currency"`
	// CanPayOnline is true while the order is unpaid and Billplz is set up.
	CanPayOnline bool `json:"can_pay_online"`
	// Receipt appears once staff have recorded the payment, so the guest can keep it on their phone.
	Receipt *receipt `json:"receipt,omitempty"`
}

type receipt struct {
	Items []ordering.ItemView `json:"items"`
	Bill  billing.Bill        `json:"bill"`
}

func Store(r *web.Request) *web.Response {
	table, err := ordering.CustomerTable(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}

	existing, err := orderForKey(r, form.OrderKey)
	if err != nil {
		return web.Fail(err)
	}
	if existing != nil {
		return replay(r, *existing, table)
	}

	order, err := ordering.Place(r, ordering.Placement{
		OrderType:      models.DineIn,
		DiningTableID:  &table.ID,
		Note:           form.Note,
		Items:          form.Items,
		PublicOrderKey: &form.OrderKey,
		ExpectedCents:  new(ordering.Cents(form.ExpectedTotal)),
	})
	if db.IsUniqueViolation(err) {
		existing, lookupErr := orderForKey(r, form.OrderKey)
		if lookupErr != nil {
			return web.Fail(lookupErr)
		}
		if existing != nil {
			return replay(r, *existing, table)
		}
	}
	if err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(summaryOf(r, order))
}

func Show(r *web.Request) *web.Response {
	table, err := ordering.TableForToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}

	order, err := ordering.GuestOrder(r, table.ID, r.PathValue("orderKey"))
	if err != nil {
		return web.Fail(err)
	}

	result := summaryOf(r, order)
	if order.PaidAt != nil {
		view, err := ordering.ViewOf(r, order)
		if err != nil {
			return web.Fail(err)
		}
		result.Receipt = &receipt{Items: view.Items, Bill: billing.Paid(order)}
	}

	return support.Data(result)
}

func orderForKey(r *web.Request, key string) (*models.Order, error) {
	order, err := model.Query[models.Order]().WhereEq("public_order_key", key).First(r)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &order, nil
}

func replay(r *web.Request, order models.Order, table models.DiningTable) *web.Response {
	if order.DiningTableID == nil || *order.DiningTableID != table.ID || order.Source != customerSource {
		return web.Invalid("order_key", "Use a new order key for this table.")
	}

	return support.Data(summaryOf(r, order))
}

func summaryOf(r *web.Request, order models.Order) summary {
	return summary{ID: order.ID, Status: order.Status, Total: order.Total.Round(2), Currency: order.Currency,
		CanPayOnline: order.PaidAt == nil && services.From(r).Billplz.Enabled()}
}
