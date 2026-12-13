package chat

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/model"

	"app/booking"
	"app/models"
)

// Fact is one plain-text statement about the restaurant, shared by the system prompt and the knowledge index.
type Fact struct {
	Key  string
	Text string
}

var serviceModes = map[string]string{
	"both":     "Dine-in and takeaway",
	"dine_in":  "Dine-in only",
	"takeaway": "Takeaway only",
}

func businessFacts(ctx context.Context, business *models.BusinessProfile) ([]Fact, error) {
	if business == nil {
		return []Fact{{"contact", "The restaurant has not entered its business details yet."}}, nil
	}

	largestTable, err := model.Query[models.DiningTable]().Max[*int64](ctx, "capacity")
	if err != nil {
		return nil, err
	}

	contact := []string{"Name: " + business.Name}
	if business.Address != nil && *business.Address != "" {
		contact = append(contact, "Address: "+*business.Address)
	}
	if business.Phone != nil && *business.Phone != "" {
		contact = append(contact, "Phone: "+*business.Phone)
	}

	mode, known := serviceModes[business.ServiceMode]
	if !known {
		mode = serviceModes["both"]
	}

	bookings := "Table bookings: not available, the restaurant is takeaway only."
	if business.ServiceMode != "takeaway" {
		tables := "No tables are set up yet."
		if largestTable != nil && *largestTable > 0 {
			tables = fmt.Sprintf("The largest table seats %d people.", *largestTable)
		}
		bookings = fmt.Sprintf("Table bookings: available up to %d days ahead. Each booking holds a table for %d minutes. %s",
			booking.MaxDaysAhead, booking.DurationMinutes, tables)
	}

	return []Fact{
		{"contact", strings.Join(contact, "\n")},
		{"hours", fmt.Sprintf("Opening hours (%s):\n%s", business.Timezone, business.HoursSummary())},
		{"halal", "Halal status: " + business.HalalSummary()},
		{"service", strings.Join([]string{
			"Order types: " + mode,
			"Dine-in customers order with the QR code on their table or through a waiter.",
			fmt.Sprintf("Prices are in %s. Service charge: %s%%. Tax: %s%%.", business.Currency, business.ServiceChargeRate.Round(2), business.TaxRate.Round(2)),
			"Payment at the counter: cash, card, or QR payment.",
		}, "\n")},
		{"bookings", bookings},
	}, nil
}
