package seeders

import laravel "go.laravel.com"

// The order mirrors the PHP DatabaseSeeder. KitchenDemo is not listed because
// db:seed would run it; it needs to stay opt-in.
var All = []laravel.Seeder{
	{Name: "business_profile", Run: businessProfile},
	{Name: "menu_categories", Run: menuCategories},
	{Name: "menu_items", Run: menuItems},
	{Name: "floor_areas", Run: floorAreas},
	{Name: "floor_layout", Run: floorLayout},
	{Name: "dining_tables", Run: diningTables},
	{Name: "employees", Run: employees},
	ChatDemo,
}
