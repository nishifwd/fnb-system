package visitbills

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/billing"
	"app/models"
	"app/support"
)

func Show(r *web.Request) *web.Response {
	visit, err := model.FromRoute[models.TableVisit](r, "tableVisit")
	if err != nil {
		return web.Fail(err)
	}
	discount, err := billing.DiscountFromQuery(r)
	if err != nil {
		return web.Fail(err)
	}

	bill, err := billing.PreviewVisit(r, visit, discount)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(bill)
}
