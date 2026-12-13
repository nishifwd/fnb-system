package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/numeric"

	"app/models"
)

var FloorArea = factory.New(func(fake *factory.Faker) models.FloorArea {
	return models.FloorArea{
		Name:      fake.Unique().Word(),
		PositionX: numeric.FromInt(0),
		PositionY: numeric.FromInt(0),
		Width:     numeric.FromInt(50),
		Height:    numeric.FromInt(50),
	}
})

func Bounds(x, y, width, height int64) func(*models.FloorArea) {
	return func(area *models.FloorArea) {
		area.PositionX = numeric.FromInt(x)
		area.PositionY = numeric.FromInt(y)
		area.Width = numeric.FromInt(width)
		area.Height = numeric.FromInt(height)
	}
}

// DiningTable makes a round table; set FloorAreaID with InArea.
var DiningTable = factory.New(func(fake *factory.Faker) models.DiningTable {
	return models.DiningTable{
		Label:     "T" + fake.Unique().Word(),
		Capacity:  int64(fake.Number(2, 8)),
		Shape:     "round",
		PositionX: fake.Decimal(0, 80, 2),
		PositionY: fake.Decimal(0, 80, 2),
	}
})

func InArea(area models.FloorArea) func(*models.DiningTable) {
	return func(table *models.DiningTable) {
		table.FloorAreaID = &area.ID
	}
}
