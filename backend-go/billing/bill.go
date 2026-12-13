package billing

import (
	"context"
	"fmt"
	"net/http"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
	"app/ordering"
)

type Business struct {
	Name    *string `json:"name"`
	Phone   *string `json:"phone"`
	Address *string `json:"address"`
}

// Bill is a receipt: a preview while the order is unpaid, the stored snapshot once paid.
type Bill struct {
	Number              string           `json:"number"`
	Business            Business         `json:"business"`
	Currency            *string          `json:"currency"`
	Destination         *string          `json:"destination"`
	Subtotal            numeric.Decimal  `json:"subtotal"`
	DiscountAmount      numeric.Decimal  `json:"discount_amount"`
	ServiceChargeRate   *numeric.Decimal `json:"service_charge_rate"`
	ServiceChargeAmount numeric.Decimal  `json:"service_charge_amount"`
	TaxRate             *numeric.Decimal `json:"tax_rate"`
	TaxAmount           numeric.Decimal  `json:"tax_amount"`
	GrandTotal          *numeric.Decimal `json:"grand_total"`
	PaymentMethod       *string          `json:"payment_method"`
	PaymentReference    *string          `json:"payment_reference"`
	PaymentQRAvailable  bool             `json:"payment_qr_available"`
	PaidAt              *string          `json:"paid_at"`
}

type OrderBill struct {
	Order ordering.OrderView `json:"order"`
	Bill  Bill               `json:"bill"`
	// OnlineIssue warns staff that an online payment needs a refund or a look.
	OnlineIssue string `json:"online_issue,omitempty"`
}

func receiptNumber(orderID int64) string {
	return fmt.Sprintf("R-%06d", orderID)
}

// Preview prices an unpaid order: the discount reduces the subtotal first, the
// service charge applies to what remains, and tax applies to both together.
func Preview(order models.Order, tableLabel *string, business *models.BusinessProfile, discountCents int64) Bill {
	subtotalCents := ordering.Cents(order.Total)
	chargeableCents := subtotalCents - discountCents

	serviceRate, taxRate := numeric.FromInt(0), numeric.FromInt(0)
	name := ordering.DefaultBusinessName
	var phone, address *string
	if business != nil {
		serviceRate, taxRate = business.ServiceChargeRate, business.TaxRate
		name, phone, address = business.Name, business.Phone, business.Address
	}
	serviceCents := percentOf(chargeableCents, serviceRate)
	taxCents := percentOf(chargeableCents+serviceCents, taxRate)

	return Bill{
		Number:              receiptNumber(order.ID),
		Business:            Business{Name: &name, Phone: phone, Address: address},
		Currency:            &order.Currency,
		Destination:         new(destination(order, tableLabel)),
		Subtotal:            ordering.FromCents(subtotalCents),
		DiscountAmount:      ordering.FromCents(discountCents),
		ServiceChargeRate:   new(serviceRate.Round(2)),
		ServiceChargeAmount: ordering.FromCents(serviceCents),
		TaxRate:             new(taxRate.Round(2)),
		TaxAmount:           ordering.FromCents(taxCents),
		GrandTotal:          new(ordering.FromCents(chargeableCents + serviceCents + taxCents)),
		PaymentQRAvailable:  business != nil && business.PaymentQRPath != nil,
	}
}

// Paid rebuilds the receipt from what was recorded at payment time.
func Paid(order models.Order) Bill {
	return Bill{
		Number: receiptNumber(order.ID),
		Business: Business{
			Name:    order.ReceiptBusinessName,
			Phone:   order.ReceiptBusinessPhone,
			Address: order.ReceiptBusinessAddress,
		},
		Currency:            order.ReceiptCurrency,
		Destination:         order.ReceiptDestination,
		Subtotal:            order.Total.Round(2),
		DiscountAmount:      order.DiscountAmount.Round(2),
		ServiceChargeRate:   ordering.RoundPointer(order.ReceiptServiceChargeRate),
		ServiceChargeAmount: order.ServiceChargeAmount.Round(2),
		TaxRate:             ordering.RoundPointer(order.ReceiptTaxRate),
		TaxAmount:           order.TaxAmount.Round(2),
		GrandTotal:          ordering.RoundPointer(order.GrandTotal),
		PaymentMethod:       order.PaymentMethod,
		PaymentReference:    order.PaymentReference,
		PaidAt:              ordering.ISOPointer(order.PaidAt),
	}
}

// PaymentValues are the order columns written when a bill is settled.
func PaymentValues(ctx context.Context, bill Bill, method string, reference *string, staffID int64) db.Values {
	return db.Values{
		"discount_amount":             bill.DiscountAmount,
		"service_charge_amount":       bill.ServiceChargeAmount,
		"tax_amount":                  bill.TaxAmount,
		"grand_total":                 bill.GrandTotal,
		"receipt_service_charge_rate": bill.ServiceChargeRate,
		"receipt_tax_rate":            bill.TaxRate,
		"payment_method":              method,
		"payment_reference":           reference,
		"payment_verified_by":         staffID,
		"paid_at":                     date.Now(ctx),
		"receipt_business_name":       bill.Business.Name,
		"receipt_business_phone":      bill.Business.Phone,
		"receipt_business_address":    bill.Business.Address,
		"receipt_currency":            bill.Currency,
		"receipt_destination":         bill.Destination,
	}
}

// DiscountCents checks a discount against the order subtotal and returns it in cents.
func PreviewCurrent(ctx context.Context, order models.Order, discountCents int64) (Bill, error) {
	label, err := TableLabel(ctx, order)
	if err != nil {
		return Bill{}, err
	}
	business, err := ordering.Business(ctx)
	if err != nil {
		return Bill{}, err
	}
	return Preview(order, label, business, discountCents), nil
}

func DiscountCents(amount numeric.Decimal, order models.Order) (int64, error) {
	cents := ordering.Cents(amount)
	if cents > ordering.Cents(order.Total) {
		return 0, ordering.Invalid("discount_amount", "Discount cannot exceed the order subtotal.")
	}

	return cents, nil
}

// TableLabel returns the label of the order's table, if it has one.
func TableLabel(ctx context.Context, order models.Order) (*string, error) {
	if order.DiningTableID == nil {
		return nil, nil
	}
	table, err := model.Find[models.DiningTable](ctx, *order.DiningTableID)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &table.Label, nil
}

// SettleOrder records the payment, reporting false when the order was already paid.
func SettleOrder(ctx context.Context, orderID int64, values db.Values) (bool, error) {
	updated, err := model.Query[models.Order]().WhereEq("id", orderID).WhereNull("paid_at").Update(ctx, values)

	return updated > 0, err
}

func Conflict(message string) error {
	return web.Errorf(http.StatusConflict, "%s", message)
}

func destination(order models.Order, tableLabel *string) string {
	if order.OrderType == models.Takeaway {
		if order.PickupName != nil && *order.PickupName != "" {
			return "Takeaway · " + *order.PickupName
		}

		return "Takeaway"
	}
	if tableLabel == nil {
		return "Table ?"
	}

	return "Table " + *tableLabel
}

func percentOf(cents int64, rate numeric.Decimal) int64 {
	share := numeric.FromInt(cents).Mul(rate).Div(numeric.FromInt(100), 0)
	whole, _ := strconv.ParseInt(share.String(), 10, 64)

	return whole
}
