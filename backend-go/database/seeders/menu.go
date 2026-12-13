package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func menuCategories(ctx context.Context) error {
	for sortOrder, name := range []string{"Coffee", "Cold Drinks", "Food", "Pastries"} {
		_, _, err := model.FirstOrCreate[models.MenuCategory](ctx,
			db.Values{"name": name},
			db.Values{"sort_order": sortOrder, "is_active": true},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

type menuItem struct {
	category     string
	name         string
	description  string
	price        string
	drinkOptions *models.DrinkOptions
}

func menuItems(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "menu_categories"); err != nil {
		return err
	}

	categories, err := model.Query[models.MenuCategory]().Get(ctx)
	if err != nil {
		return err
	}
	categoryIDs := make(map[string]int64, len(categories))
	for _, category := range categories {
		categoryIDs[category.Name] = category.ID
	}

	for sortOrder, item := range demoMenuItems() {
		values := db.Values{
			"description":   item.description,
			"price":         numeric.MustParse(item.price),
			"is_available":  true,
			"is_drink":      item.drinkOptions != nil,
			"drink_options": drinkOptionsJSON(item.drinkOptions),
			"sort_order":    sortOrder,
		}
		_, _, err := model.FirstOrCreate[models.MenuItem](ctx,
			db.Values{"menu_category_id": categoryIDs[item.category], "name": item.name},
			values,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func drinkOptionsJSON(options *models.DrinkOptions) *db.JSON[models.DrinkOptions] {
	if options == nil {
		return nil
	}

	return &db.JSON[models.DrinkOptions]{V: *options}
}

func demoMenuItems() []menuItem {
	hotOrCold := &models.DrinkOptions{Temperature: true, Sugar: true, Ice: true, Sizes: []string{"standard", "large"}}
	plain := &models.DrinkOptions{Sizes: []string{"standard"}}
	iced := &models.DrinkOptions{Sugar: true, Ice: true, Sizes: []string{"standard", "large"}}
	icedStandard := &models.DrinkOptions{Sugar: true, Ice: true, Sizes: []string{"standard"}}

	return []menuItem{
		{"Coffee", "Flat White", "Double espresso with steamed milk", "12.00", hotOrCold},
		{"Coffee", "Americano", "Espresso topped with hot water", "9.00", hotOrCold},
		{"Coffee", "Espresso", "A double shot of espresso", "7.00", plain},
		{"Cold Drinks", "Iced Matcha Latte", "Matcha and milk over ice", "14.00", iced},
		{"Cold Drinks", "Lemon Iced Tea", "Black tea with lemon", "8.00", icedStandard},
		{"Cold Drinks", "Bottled Water", "Still drinking water", "3.00", plain},
		{"Food", "Chicken Sandwich", "Grilled chicken, lettuce, and tomato", "16.00", nil},
		{"Food", "Nasi Lemak", "Coconut rice with sambal, egg, and cucumber", "13.00", nil},
		{"Food", "Egg Mayo Toast", "Toasted bread with egg mayonnaise", "10.00", nil},
		{"Pastries", "Butter Croissant", "Baked fresh each morning", "9.00", nil},
		{"Pastries", "Banana Bread", "A slice of banana bread", "8.00", nil},
	}
}
