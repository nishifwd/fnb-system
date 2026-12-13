package dashboard

import (
	"cmp"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/ordering"
	"app/support"
)

type method struct {
	Method *string         `json:"method"`
	Total  numeric.Decimal `json:"total"`
	Orders int             `json:"orders"`
}

type currencySummary struct {
	Currency    string          `json:"currency"`
	Total       numeric.Decimal `json:"total"`
	Last7Days   numeric.Decimal `json:"last_7_days"`
	Last30Days  numeric.Decimal `json:"last_30_days"`
	PaidOrders  int             `json:"paid_orders"`
	Methods     []method        `json:"methods"`
	totalCents  int64
	weekCents   int64
	monthCents  int64
	methodTotal map[string]*methodTotal
}

type methodTotal struct {
	method *string
	cents  int64
	orders int
}

type payment struct {
	Currency        string
	ReceiptCurrency *string
	PaymentMethod   *string
	GrandTotal      numeric.Decimal
	PaidAt          time.Time
}

// Show totals the recorded payments per currency and payment method, using the
// currency printed on the receipt and the date the payment was taken.
func Show(r *web.Request) *web.Response {
	business, err := ordering.Business(r)
	if err != nil {
		return web.Fail(err)
	}

	payments, err := paidOrders(r)
	if err != nil {
		return web.Fail(err)
	}

	now := date.Now(r)
	weekStart, monthStart := now.AddDate(0, 0, -7), now.AddDate(0, 0, -30)
	businessCurrency := ordering.CurrencyOf(business)
	totals := map[string]*currencySummary{businessCurrency: newSummary(businessCurrency)}

	for _, paid := range payments {
		currency := cmp.Or(deref(paid.ReceiptCurrency), paid.Currency)
		if totals[currency] == nil {
			totals[currency] = newSummary(currency)
		}
		summary := totals[currency]

		cents := ordering.Cents(paid.GrandTotal)
		summary.totalCents += cents
		if !paid.PaidAt.Before(weekStart) {
			summary.weekCents += cents
		}
		if !paid.PaidAt.Before(monthStart) {
			summary.monthCents += cents
		}
		summary.PaidOrders++

		key := deref(paid.PaymentMethod)
		if paid.PaymentMethod == nil {
			key = "\x00"
		}
		if summary.methodTotal[key] == nil {
			summary.methodTotal[key] = &methodTotal{method: paid.PaymentMethod}
		}
		summary.methodTotal[key].cents += cents
		summary.methodTotal[key].orders++
	}

	return support.Data(map[string]any{"currencies": ordered(totals, businessCurrency)})
}

func newSummary(currency string) *currencySummary {
	return &currencySummary{Currency: currency, methodTotal: map[string]*methodTotal{}}
}

func ordered(totals map[string]*currencySummary, businessCurrency string) []*currencySummary {
	others := make([]string, 0, len(totals))
	for currency := range totals {
		if currency != businessCurrency {
			others = append(others, currency)
		}
	}
	slices.Sort(others)

	summaries := make([]*currencySummary, 0, len(totals))
	for _, currency := range append([]string{businessCurrency}, others...) {
		summary := totals[currency]
		summary.Total = ordering.FromCents(summary.totalCents)
		summary.Last7Days = ordering.FromCents(summary.weekCents)
		summary.Last30Days = ordering.FromCents(summary.monthCents)

		summary.Methods = make([]method, 0, len(summary.methodTotal))
		for _, total := range summary.methodTotal {
			summary.Methods = append(summary.Methods, method{Method: total.method, Total: ordering.FromCents(total.cents), Orders: total.orders})
		}
		slices.SortFunc(summary.Methods, func(a, b method) int { return cmp.Compare(deref(a.Method), deref(b.Method)) })
		summaries = append(summaries, summary)
	}

	return summaries
}

func paidOrders(r *web.Request) ([]payment, error) {
	return db.Table("orders").
		Select("currency", "receipt_currency", "payment_method", "grand_total", "paid_at").
		WhereNotNull("paid_at").WhereNotNull("grand_total").
		Get[payment](r)
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
