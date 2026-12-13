package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var MenuCategory = factory.New(func(fake *factory.Faker) models.MenuCategory {
	return models.MenuCategory{
		Name:     fake.Unique().Company(),
		IsActive: true,
	}
})

var MenuItem = factory.New(func(fake *factory.Faker) models.MenuItem {
	description := fake.Sentence()

	return models.MenuItem{
		Name:        fake.Words(2),
		Description: &description,
		Price:       fake.Decimal(2, 50, 2),
		IsAvailable: true,
	}
})

func InCategory(category models.MenuCategory) func(*models.MenuItem) {
	return func(item *models.MenuItem) {
		item.MenuCategoryID = category.ID
	}
}
