package billingorders

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/billing"
	"app/billplz"
	"app/models"
	"app/ordering"
	"app/support"
)

const perPage = 20

type history struct {
	Orders []ordering.OrderView `json:"orders"`
	Page   int                  `json:"page"`
	Pages  int                  `json:"pages"`
	Total  int                  `json:"total"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.PlaceOrders()); err != nil {
		return web.Fail(err)
	}
	filter, page, err := historyQuery(r)
	if err != nil {
		return web.Fail(err)
	}

	orders, err := model.Query[models.Order]().
		When(filter == "paid", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNotNull("paid_at")
		}).
		When(filter == "unpaid", func(q *model.Builder[models.Order]) *model.Builder[models.Order] {
			return q.WhereNull("paid_at")
		}).
		Latest("created_at").OrderByDesc("id").
		Paginate(r, pagination.Page{Number: page, Size: perPage})
	if err != nil {
		return web.Fail(err)
	}

	views, err := ordering.Views(r, orders.Items())
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(history{Orders: views, Page: orders.CurrentPage(), Pages: orders.LastPage(), Total: orders.Total()})
}

func Show(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.PlaceOrders()); err != nil {
		return web.Fail(err)
	}
	discount, err := billing.DiscountFromQuery(r)
	if err != nil {
		return web.Fail(err)
	}

	discountCents, err := billing.DiscountCents(discount, order)
	if err != nil {
		return web.Fail(err)
	}
	view, err := ordering.ViewOf(r, order)
	if err != nil {
		return web.Fail(err)
	}
	issue := billplz.Issue(r, order.ID)
	if order.PaidAt != nil {
		return support.Data(billing.OrderBill{Order: view, Bill: billing.Paid(order), OnlineIssue: issue})
	}
	business, err := ordering.Business(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(billing.OrderBill{Order: view, Bill: billing.Preview(order, view.TableLabel, business, discountCents), OnlineIssue: issue})
}
