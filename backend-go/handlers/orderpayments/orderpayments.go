package orderpayments

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/billing"
	"app/billplz"
	"app/models"
	"app/ordering"
	"app/support"
)

func Store(r *web.Request) *web.Response {
	order, err := model.FromRoute[models.Order](r, "order")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.PlaceOrders()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[billing.Payment]()
	if err != nil {
		return web.Fail(err)
	}

	label, err := billing.TableLabel(r, order)
	if err != nil {
		return web.Fail(err)
	}
	discountCents, err := billing.DiscountCents(form.DiscountAmount, order)
	if err != nil {
		return web.Fail(err)
	}
	business, err := ordering.Business(r)
	if err != nil {
		return web.Fail(err)
	}
	bill := billing.Preview(order, label, business, discountCents)
	if ordering.Cents(form.ExpectedGrandTotal) != ordering.Cents(*bill.GrandTotal) {
		return web.Abortf(http.StatusConflict, "The bill total changed. Review the updated amount before recording payment.")
	}

	detail, err := db.TransactionValue(r, func(ctx context.Context) (billing.OrderBill, error) {
		if order.TableVisitID != nil && order.DiningTableID != nil {
			if _, err := model.Query[models.DiningTable]().LockForUpdate().Find(ctx, *order.DiningTableID); err != nil {
				return billing.OrderBill{}, err
			}
		}

		values := billing.PaymentValues(ctx, bill, form.PaymentMethod, form.PaymentReference, models.CurrentUser(r).ID)
		settled, err := billing.SettleOrder(ctx, order.ID, values)
		if err != nil {
			return billing.OrderBill{}, err
		}
		if !settled {
			return billing.OrderBill{}, billing.Conflict("Payment has already been recorded for this order. Refresh and try again.")
		}

		paid, err := model.Find[models.Order](ctx, order.ID)
		if err != nil {
			return billing.OrderBill{}, err
		}
		if paid.TableVisitID != nil {
			if _, err := ordering.CloseIfSettled(ctx, *paid.TableVisitID); err != nil {
				return billing.OrderBill{}, err
			}
		}

		view, err := ordering.ViewOf(ctx, paid)

		return billing.OrderBill{Order: view, Bill: billing.Paid(paid)}, err
	})
	if err != nil {
		return web.Fail(err)
	}

	billplz.CancelOpen(r, order.ID)

	return support.Data(detail)
}
