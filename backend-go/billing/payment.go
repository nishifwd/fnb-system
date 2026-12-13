package billing

import (
	"strings"

	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/ordering"
)

const maxAmount = 99999999.99

// Payment is the body staff submit to settle an order or a table.
type Payment struct {
	PaymentMethod      string          `json:"payment_method"`
	PaymentReference   *string         `json:"payment_reference"`
	ConfirmedPayment   *bool           `json:"confirmed_payment"`
	DiscountAmount     numeric.Decimal `json:"discount_amount"`
	ExpectedGrandTotal numeric.Decimal `json:"expected_grand_total"`
}

func (f *Payment) Rules() validation.Rules {
	needsConfirmation := f.PaymentMethod == "card" || f.PaymentMethod == "qr"

	return validation.For(f,
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("cash", "card", "qr")),
		rule.Field(&f.PaymentReference, rule.Max(100)),
		rule.Field(&f.ConfirmedPayment,
			rule.When(needsConfirmation, rule.Required, rule.Accepted),
			rule.When(!needsConfirmation, rule.Prohibited),
		),
		rule.Field(&f.DiscountAmount, rule.Required, rule.Min(0), rule.Max(maxAmount), rule.DecimalBetween(0, 2)),
		rule.Field(&f.ExpectedGrandTotal, rule.Required, rule.Min(0), rule.Max(maxAmount), rule.DecimalBetween(0, 2)),
	)
}

// DiscountFromQuery reads the optional discount_amount query parameter of the
// bill previews, failing with a 422 the way a validated request would.
func DiscountFromQuery(r *web.Request) (numeric.Decimal, error) {
	query := r.URL.Query()
	if !query.Has("discount_amount") {
		return numeric.FromInt(0), nil
	}

	text := strings.TrimSpace(query.Get("discount_amount"))
	if text == "" {
		return numeric.Decimal{}, ordering.Invalid("discount_amount", "The discount amount field is required.")
	}
	amount, err := numeric.Parse(text)
	if err != nil {
		return numeric.Decimal{}, ordering.Invalid("discount_amount", "The discount amount field must be a number.")
	}

	form := struct {
		DiscountAmount numeric.Decimal `json:"discount_amount"`
	}{amount}
	failed, err := validation.Validate(r, &form,
		rule.Field(&form.DiscountAmount, rule.Min(0), rule.Max(maxAmount), rule.DecimalBetween(0, 2)),
	)
	if err != nil {
		return numeric.Decimal{}, err
	}
	if len(failed) > 0 {
		return numeric.Decimal{}, &web.InputError{Fields: failed}
	}

	return amount, nil
}
