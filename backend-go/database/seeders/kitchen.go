package seeders

import (
	"context"
	"log/slog"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/str"

	"app/models"
	"app/ordering"
)

const kitchenDemoNote = "Demo order: food and drinks from the same table"

// KitchenDemo seeds an open DEMO table order with drink and food lines for the kitchen board.
var KitchenDemo = laravel.Seeder{Name: "kitchen_demo", Run: kitchenDemo}

type kitchenLine struct {
	category    string
	name        string
	price       string
	quantity    int64
	isDrink     bool
	preparation *models.Preparation
	remark      *string
}

func kitchenDemo(ctx context.Context) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		area, _, err := model.FirstOrCreate[models.FloorArea](ctx,
			db.Values{"name": "Indoor"},
			db.Values{
				"sort_order": 0,
				"position_x": numeric.FromInt(0), "position_y": numeric.FromInt(0),
				"width": numeric.FromInt(100), "height": numeric.FromInt(100),
			},
		)
		if err != nil {
			return err
		}
		table, _, err := model.FirstOrCreate[models.DiningTable](ctx,
			db.Values{"label": "DEMO"},
			db.Values{
				"floor_area_id": area.ID, "capacity": 4, "shape": "square", "rotation": 0,
				"position_x": numeric.FromInt(30), "position_y": numeric.FromInt(70),
				"qr_token": str.Random(models.QRTokenLength),
			},
		)
		if err != nil {
			return err
		}

		exists, err := model.Query[models.Order]().
			WhereEq("dining_table_id", table.ID).WhereEq("note", kitchenDemoNote).
			WhereNe("status", models.OrderServed).
			Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			slog.InfoContext(ctx, "The open DEMO table order already exists.")

			return nil
		}

		categories := map[string]models.MenuCategory{}
		for offset, name := range []string{"Demo Drinks", "Demo Food"} {
			category, _, err := model.FirstOrCreate[models.MenuCategory](ctx,
				db.Values{"name": name},
				db.Values{"sort_order": 90 + offset, "is_active": true},
			)
			if err != nil {
				return err
			}
			categories[name] = category
		}

		var items []models.OrderItem
		var totalCents int64
		for _, line := range kitchenLines() {
			item, err := kitchenMenuItem(ctx, categories[line.category], line)
			if err != nil {
				return err
			}

			lineCents := ordering.Cents(item.Price) * line.quantity
			totalCents += lineCents
			orderItem := models.OrderItem{
				MenuItemID: &item.ID,
				Name:       item.Name,
				UnitPrice:  item.Price,
				Quantity:   line.quantity,
				LineTotal:  ordering.FromCents(lineCents),
				IsDrink:    line.isDrink,
				Status:     models.OrderPlaced,
				Remark:     line.remark,
			}
			if line.preparation != nil {
				orderItem.Preparation = new(db.NewJSON(*line.preparation))
			}
			items = append(items, orderItem)
		}

		business, err := ordering.Business(ctx)
		if err != nil {
			return err
		}
		visit, err := ordering.OpenVisit(ctx, table.ID)
		if err != nil {
			return err
		}

		order := models.Order{
			DiningTableID: &table.ID,
			TableVisitID:  &visit.ID,
			OrderType:     models.DineIn,
			Source:        "staff",
			Status:        models.OrderPlaced,
			Currency:      ordering.CurrencyOf(business),
			Total:         ordering.FromCents(totalCents),
			Note:          new(kitchenDemoNote),
		}
		if user, err := model.Query[models.User]().OrderBy("id").First(ctx); err == nil {
			order.CreatedBy = &user.ID
		} else if !db.IsNotFound(err) {
			return err
		}
		if err := model.Create(ctx, &order); err != nil {
			return err
		}
		for i := range items {
			items[i].OrderID = order.ID
		}
		if err := model.CreateMany(ctx, items); err != nil {
			return err
		}

		slog.InfoContext(ctx, "Created DEMO table order with 3 drink lines and 2 food lines.", "order", order.ID)

		return nil
	})
}

func kitchenMenuItem(ctx context.Context, category models.MenuCategory, line kitchenLine) (models.MenuItem, error) {
	var options any
	if line.isDrink {
		options = db.NewJSON(models.DrinkOptions{Temperature: true, Sugar: true, Ice: true, Sizes: []string{"standard", "large"}})
	}

	item, _, err := model.FirstOrCreate[models.MenuItem](ctx,
		db.Values{"menu_category_id": category.ID, "name": line.name},
		db.Values{
			"description":   "Kitchen board demo item",
			"price":         numeric.MustParse(line.price),
			"is_available":  true,
			"is_drink":      line.isDrink,
			"drink_options": options,
			"sort_order":    0,
		},
	)

	return item, err
}

func kitchenLines() []kitchenLine {
	iced := func(size, sugar, ice string) *models.Preparation {
		return &models.Preparation{Temperature: new("iced"), Sugar: &sugar, Ice: &ice, Size: size}
	}

	return []kitchenLine{
		{"Demo Drinks", "Sirap Bandung", "6.00", 2, true, iced("large", "less", "less"), nil},
		{"Demo Drinks", "Teh Ais", "5.00", 1, true, iced("standard", "standard", "normal"), nil},
		{"Demo Drinks", "Limau Ais", "5.00", 1, true, iced("standard", "less", "normal"), nil},
		{"Demo Food", "Nasi Lemak", "13.00", 1, false, nil, new("Without sambal")},
		{"Demo Food", "Mee Goreng", "12.00", 1, false, nil, new("Less spicy")},
	}
}
