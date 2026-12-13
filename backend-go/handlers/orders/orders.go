package orders

import (
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/ordering"
	"app/support"
)

type StoreOrder struct {
	OrderType     string          `json:"order_type"`
	DiningTableID *int64          `json:"dining_table_id"`
	PickupName    *string         `json:"pickup_name"`
	Note          *string         `json:"note"`
	Items         []ordering.Item `json:"items"`
}

func (f *StoreOrder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrderType, rule.Required, rule.In(models.DineIn, models.Takeaway)),
		rule.Field(&f.DiningTableID,
			rule.When(f.OrderType == models.DineIn, rule.Required),
			rule.When(f.OrderType == models.Takeaway, rule.Prohibited),
			model.Exists[models.DiningTable](),
		),
		rule.Field(&f.PickupName, rule.Max(100), rule.When(f.OrderType == models.DineIn, rule.Prohibited)),
		rule.Field(&f.Note, rule.Max(1000)),
		rule.Field(&f.Items, rule.Required, rule.Min(1), rule.Max(30)),
	)
}

func Index(r *web.Request) *web.Response {
	orders, err := model.Query[models.Order]().
		WhereNe("status", models.OrderServed).
		Latest("created_at").OrderByDesc("id").
		Limit(100).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	views, err := ordering.Views(r, orders)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(views)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreOrder]()
	if err != nil {
		return web.Fail(err)
	}

	order, err := ordering.Place(r, ordering.Placement{
		OrderType:     form.OrderType,
		DiningTableID: form.DiningTableID,
		PickupName:    form.PickupName,
		Note:          form.Note,
		Items:         form.Items,
		Creator:       models.CurrentUser(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	view, err := ordering.ViewOf(r, order)
	if err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(view)
}
