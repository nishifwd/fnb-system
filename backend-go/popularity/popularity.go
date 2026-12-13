// Package popularity ranks menu items by how often customers order them.
package popularity

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

const (
	DefaultLimit = 5
	DefaultDays  = 30
)

type ordered struct {
	Name    string
	Ordered int64
}

// TopItemNames returns the most ordered items that customers can still order,
// most ordered first, over the last days days.
func TopItemNames(ctx context.Context, limit, days int) ([]string, error) {
	available, err := model.Query[models.MenuItem]().
		WhereEq("is_available", true).
		WhereIn("menu_category_id", model.Query[models.MenuCategory]().WhereEq("is_active", true).Select("id")).
		Pluck[string](ctx, "name")
	if err != nil {
		return nil, err
	}
	if len(available) == 0 {
		return []string{}, nil
	}

	rows, err := db.Table("order_items").
		Join("orders", "orders.id", "=", "order_items.order_id").
		WhereGe("orders.created_at", date.Now(ctx).AddDate(0, 0, -days)).
		WhereIn("order_items.name", available).
		SelectRaw("order_items.name as name, SUM(order_items.quantity) as ordered").
		GroupBy("order_items.name").
		OrderByDesc("ordered").OrderBy("order_items.name").
		Limit(limit).
		Get[ordered](ctx)
	if err != nil {
		return nil, err
	}

	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}

	return names, nil
}
