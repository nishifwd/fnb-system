package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var BusinessProfile = factory.New(func(fake *factory.Faker) models.BusinessProfile {
	phone := fake.PhoneNumber()
	address := fake.StreetAddress()

	return models.BusinessProfile{
		ID:          1,
		Name:        fake.Company(),
		Phone:       &phone,
		Address:     &address,
		Currency:    "MYR",
		ServiceMode: "both",
	}
})
