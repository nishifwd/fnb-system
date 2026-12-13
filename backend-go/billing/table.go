package billing

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/ordering"
)

// TableBill is the combined bill of every unpaid order of a table visit.
type TableBill struct {
	VisitID             int64           `json:"visit_id"`
	TableLabel          string          `json:"table_label"`
	Number              string          `json:"number"`
	Currency            string          `json:"currency"`
	Subtotal            numeric.Decimal `json:"subtotal"`
	DiscountAmount      numeric.Decimal `json:"discount_amount"`
	ServiceChargeAmount numeric.Decimal `json:"service_charge_amount"`
	TaxAmount           numeric.Decimal `json:"tax_amount"`
	GrandTotal          numeric.Decimal `json:"grand_total"`
	PaymentQRAvailable  bool            `json:"payment_qr_available"`
	PaymentMethod       *string         `json:"payment_method"`
	PaymentReference    *string         `json:"payment_reference"`
	PaidAt              *string         `json:"paid_at"`
	Orders              []OrderBill     `json:"orders"`
}

// PreviewVisit prices the visit's unpaid orders, sharing the discount between
// them in proportion to their subtotals.
func PreviewVisit(ctx context.Context, visit models.TableVisit, discount numeric.Decimal) (TableBill, error) {
	table, err := model.Find[models.DiningTable](ctx, visit.DiningTableID)
	if err != nil {
		return TableBill{}, err
	}
	return previewVisit(ctx, visit, table, discount)
}

func previewVisit(ctx context.Context, visit models.TableVisit, table models.DiningTable, discount numeric.Decimal) (TableBill, error) {
	if visit.ClosedAt != nil || table.ActiveVisitID == nil || *table.ActiveVisitID != visit.ID {
		return TableBill{}, Conflict("This table visit has ended.")
	}

	orders, err := model.Query[models.Order]().
		WhereEq("table_visit_id", visit.ID).WhereNull("paid_at").OrderBy("id").Get(ctx)
	if err != nil {
		return TableBill{}, err
	}
	if len(orders) == 0 {
		return TableBill{}, Conflict("There are no unpaid orders for this table.")
	}

	var subtotalCents int64
	for _, order := range orders {
		if order.Currency != orders[0].Currency {
			return TableBill{}, Conflict("Orders with different currencies must be paid separately.")
		}
		subtotalCents += ordering.Cents(order.Total)
	}
	discountCents := ordering.Cents(discount)
	if discountCents > subtotalCents {
		return TableBill{}, ordering.Invalid("discount_amount", "Discount cannot exceed the table subtotal.")
	}

	business, err := ordering.Business(ctx)
	if err != nil {
		return TableBill{}, err
	}
	views, err := ordering.Views(ctx, orders)
	if err != nil {
		return TableBill{}, err
	}

	bill := TableBill{
		VisitID:            visit.ID,
		TableLabel:         table.Label,
		Number:             fmt.Sprintf("T-%06d", visit.ID),
		Currency:           orders[0].Currency,
		PaymentQRAvailable: business != nil && business.PaymentQRPath != nil,
		Orders:             make([]OrderBill, 0, len(orders)),
	}
	var subtotal, discounted, service, tax, grand int64
	remaining := discountCents
	for index, order := range orders {
		orderCents := ordering.Cents(order.Total)
		share := remaining
		if index != len(orders)-1 {
			share = discountCents * orderCents / max(1, subtotalCents)
		}
		remaining -= share

		entry := Preview(order, views[index].TableLabel, business, share)
		bill.Orders = append(bill.Orders, OrderBill{Order: views[index], Bill: entry})
		subtotal += ordering.Cents(entry.Subtotal)
		discounted += ordering.Cents(entry.DiscountAmount)
		service += ordering.Cents(entry.ServiceChargeAmount)
		tax += ordering.Cents(entry.TaxAmount)
		grand += ordering.Cents(*entry.GrandTotal)
	}
	bill.Subtotal = ordering.FromCents(subtotal)
	bill.DiscountAmount = ordering.FromCents(discounted)
	bill.ServiceChargeAmount = ordering.FromCents(service)
	bill.TaxAmount = ordering.FromCents(tax)
	bill.GrandTotal = ordering.FromCents(grand)

	return bill, nil
}

// PayVisit settles every unpaid order of the visit in one verified payment.
func PayVisit(ctx context.Context, visit models.TableVisit, payment Payment, staffID int64) (TableBill, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (TableBill, error) {
		table, err := model.Query[models.DiningTable]().LockForUpdate().Find(ctx, visit.DiningTableID)
		if err != nil {
			return TableBill{}, err
		}
		locked, err := model.Query[models.TableVisit]().LockForUpdate().Find(ctx, visit.ID)
		if err != nil {
			return TableBill{}, err
		}

		bill, err := previewVisit(ctx, locked, table, payment.DiscountAmount)
		if err != nil {
			return TableBill{}, err
		}
		if ordering.Cents(payment.ExpectedGrandTotal) != ordering.Cents(bill.GrandTotal) {
			return TableBill{}, Conflict("The table bill changed. Review the updated amount before recording payment.")
		}

		for _, entry := range bill.Orders {
			values := PaymentValues(ctx, entry.Bill, payment.PaymentMethod, payment.PaymentReference, staffID)
			settled, err := SettleOrder(ctx, entry.Order.ID, values)
			if err != nil {
				return TableBill{}, err
			}
			if !settled {
				return TableBill{}, ordering.Invalid("orders", "A table order changed. Refresh the bill and try again.")
			}
		}
		if _, err := ordering.CloseIfSettled(ctx, locked.ID); err != nil {
			return TableBill{}, err
		}

		bill.PaymentMethod = &payment.PaymentMethod
		bill.PaymentReference = payment.PaymentReference
		bill.PaidAt = new(ordering.ISO(date.Now(ctx)))

		return bill, nil
	})
}
