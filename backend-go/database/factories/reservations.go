package factories

import (
	"strings"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Reservation = factory.New(func(fake *factory.Faker) models.Reservation {
	start := fake.Future(7 * 24 * time.Hour).UTC().Truncate(time.Minute)

	return models.Reservation{
		Reference:    strings.ToUpper(fake.Unique().Alphanumeric(6)),
		CustomerName: fake.Name(),
		Phone:        "012-345 6789",
		PartySize:    2,
		StartsAt:     start,
		EndsAt:       start.Add(90 * time.Minute),
		Status:       models.ReservationConfirmed,
		Source:       "staff",
	}
})
