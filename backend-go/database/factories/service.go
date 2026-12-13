package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"
	"go.laravel.com/str"

	"app/models"
)

var ServiceBusiness = BusinessProfile

var ServiceTable = factory.New(func(fake *factory.Faker) models.DiningTable {
	token := str.Random(models.QRTokenLength)

	return models.DiningTable{
		Label:     "T" + fake.Unique().Alphanumeric(8),
		Capacity:  int64(fake.Number(2, 8)),
		Shape:     "round",
		PositionX: numeric.FromInt(30),
		PositionY: numeric.FromInt(70),
		QRToken:   &token,
		QREnabled: true,
	}
})

var ServiceCategory = factory.New(func(fake *factory.Faker) models.MenuCategory {
	return models.MenuCategory{Name: fake.Unique().Alphanumeric(10), IsActive: true}
})

var ServiceMenuItem = factory.New(func(fake *factory.Faker) models.MenuItem {
	return models.MenuItem{
		Name:        fake.Words(2),
		Price:       fake.Decimal(2, 50, 2),
		IsAvailable: true,
	}
})

// ServiceOrder makes an unpaid dine-in order without lines; set DiningTableID to attach a table.
var ServiceOrder = factory.New(func(fake *factory.Faker) models.Order {
	return models.Order{
		Status:    models.OrderPlaced,
		OrderType: models.DineIn,
		Total:     numeric.New(0, 2),
	}
})

var ServiceOrderItem = factory.New(func(fake *factory.Faker) models.OrderItem {
	return models.OrderItem{
		Name:      "Coffee",
		UnitPrice: numeric.MustParse("12.00"),
		Quantity:  1,
		LineTotal: numeric.MustParse("12.00"),
		Status:    models.OrderPlaced,
	}
})

var ServiceArea = factory.New(func(fake *factory.Faker) models.FloorArea {
	return models.FloorArea{
		Name:      fake.Unique().Alphanumeric(8),
		PositionX: numeric.FromInt(0),
		PositionY: numeric.FromInt(0),
		Width:     numeric.FromInt(50),
		Height:    numeric.FromInt(50),
	}
})
