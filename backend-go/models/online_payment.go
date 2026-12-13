package models

import "time"

// OnlinePayment is one Billplz bill raised for an order. Status is "due" until Billplz confirms payment,
// then "paid"; "duplicate" and "mismatch" mean money arrived that staff must look at.
type OnlinePayment struct {
	ID          int64      `json:"id"`
	OrderID     int64      `json:"order_id"`
	BillID      string     `json:"bill_id"`
	URL         string     `json:"url"`
	AmountCents int64      `json:"amount_cents"`
	Status      string     `json:"status" db:",default"`
	PaidAt      *time.Time `json:"paid_at"`
	CreatedAt   time.Time  `json:"-"`
	UpdatedAt   time.Time  `json:"-"`
}
