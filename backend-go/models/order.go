package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

const (
	OrderPlaced    = "placed"
	OrderPreparing = "preparing"
	OrderReady     = "ready"
	OrderServed    = "served"

	DineIn   = "dine_in"
	Takeaway = "takeaway"
)

type Order struct {
	ID                       int64            `json:"id"`
	DiningTableID            *int64           `json:"dining_table_id"`
	TableVisitID             *int64           `json:"table_visit_id"`
	CreatedBy                *int64           `json:"-"`
	Status                   string           `json:"status" db:",default"`
	Total                    numeric.Decimal  `json:"total"`
	Note                     *string          `json:"note"`
	OrderType                string           `json:"order_type" db:",default"`
	PickupName               *string          `json:"pickup_name"`
	Currency                 string           `json:"currency" db:",default"`
	Source                   string           `json:"source" db:",default"`
	PublicOrderKey           *string          `json:"-"`
	DiscountAmount           numeric.Decimal  `json:"discount_amount" db:",default"`
	ServiceChargeAmount      numeric.Decimal  `json:"service_charge_amount" db:",default"`
	TaxAmount                numeric.Decimal  `json:"tax_amount" db:",default"`
	GrandTotal               *numeric.Decimal `json:"grand_total"`
	ReceiptServiceChargeRate *numeric.Decimal `json:"receipt_service_charge_rate"`
	ReceiptTaxRate           *numeric.Decimal `json:"receipt_tax_rate"`
	PaymentMethod            *string          `json:"payment_method"`
	PaymentReference         *string          `json:"payment_reference"`
	PaymentVerifiedBy        *int64           `json:"-"`
	PaidAt                   *time.Time       `json:"paid_at"`
	ReceiptBusinessName      *string          `json:"receipt_business_name"`
	ReceiptBusinessPhone     *string          `json:"receipt_business_phone"`
	ReceiptBusinessAddress   *string          `json:"receipt_business_address"`
	ReceiptCurrency          *string          `json:"receipt_currency"`
	ReceiptDestination       *string          `json:"receipt_destination"`
	CreatedAt                time.Time        `json:"created_at"`
	UpdatedAt                time.Time        `json:"-"`
}

type Preparation struct {
	Temperature *string `json:"temperature"`
	Sugar       *string `json:"sugar"`
	Ice         *string `json:"ice"`
	Size        string  `json:"size"`
}

type OrderItem struct {
	ID          int64                 `json:"id"`
	OrderID     int64                 `json:"order_id"`
	MenuItemID  *int64                `json:"menu_item_id"`
	Name        string                `json:"name"`
	UnitPrice   numeric.Decimal       `json:"unit_price"`
	Quantity    int64                 `json:"quantity"`
	LineTotal   numeric.Decimal       `json:"line_total"`
	Preparation *db.JSON[Preparation] `json:"preparation"`
	Remark      *string               `json:"remark"`
	IsDrink     bool                  `json:"is_drink" db:",default"`
	Status      string                `json:"status" db:",default"`
	CreatedAt   time.Time             `json:"-"`
	UpdatedAt   time.Time             `json:"-"`
}
