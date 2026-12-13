package visitpayments

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/billing"
	"app/billplz"
	"app/models"
	"app/support"
)

func Store(r *web.Request) *web.Response {
	visit, err := model.FromRoute[models.TableVisit](r, "tableVisit")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[billing.Payment]()
	if err != nil {
		return web.Fail(err)
	}

	bill, err := billing.PayVisit(r, visit, form, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}

	orderIDs := make([]int64, 0, len(bill.Orders))
	for _, entry := range bill.Orders {
		orderIDs = append(orderIDs, entry.Order.ID)
	}
	billplz.CancelOpen(r, orderIDs...)

	return support.Data(bill)
}
