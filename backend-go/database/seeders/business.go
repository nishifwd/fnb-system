package seeders

import (
	"context"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func businessProfile(ctx context.Context) error {
	_, _, err := model.FirstOrCreate[models.BusinessProfile](ctx,
		db.Values{"id": 1},
		db.Values{
			"name":     "Demo Café",
			"phone":    "03-0000 0000",
			"address":  "Kuala Lumpur, Malaysia",
			"currency": "MYR",
		},
	)

	return err
}

func floorAreas(ctx context.Context) error {
	indoor, _, err := model.FirstOrCreate[models.FloorArea](ctx,
		db.Values{"name": "Indoor"},
		db.Values{"sort_order": 0, "position_x": dec(0), "position_y": dec(0), "width": dec(65), "height": dec(100)},
	)
	if err != nil {
		return err
	}

	hasOutdoor, err := model.Query[models.FloorArea]().Where("name", "=", "Outdoor").Exists(ctx)
	if err != nil {
		return err
	}
	if !hasOutdoor && indoor.Width.Equal(numeric.MustParse("100")) {
		if err := model.Update(ctx, &indoor, db.Values{"width": dec(65)}); err != nil {
			return err
		}
	}

	_, _, err = model.FirstOrCreate[models.FloorArea](ctx,
		db.Values{"name": "Outdoor"},
		db.Values{"sort_order": 1, "position_x": dec(65), "position_y": dec(0), "width": dec(35), "height": dec(100)},
	)

	return err
}

func floorLayout(ctx context.Context) error {
	_, _, err := model.FirstOrCreate[models.FloorLayout](ctx,
		db.Values{"id": 1},
		db.Values{"entrance_x": dec(50), "entrance_y": dec(100)},
	)

	return err
}

func diningTables(ctx context.Context) error {
	areas := map[string]int64{}
	for _, name := range []string{"Indoor", "Outdoor"} {
		area, err := model.Query[models.FloorArea]().Where("name", "=", name).First(ctx)
		if err != nil {
			return err
		}
		areas[name] = area.ID
	}

	tables := []struct {
		label, area, shape       string
		capacity, rotation, x, y int
	}{
		{"T1", "Indoor", "round", 2, 0, 20, 25},
		{"T2", "Indoor", "square", 4, 0, 60, 55},
		{"T3", "Outdoor", "rectangle", 6, 90, 45, 40},
	}
	for _, table := range tables {
		_, _, err := model.FirstOrCreate[models.DiningTable](ctx,
			db.Values{"label": table.label},
			db.Values{
				"floor_area_id": areas[table.area], "capacity": table.capacity, "shape": table.shape,
				"rotation": table.rotation, "position_x": dec(table.x), "position_y": dec(table.y),
			},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func dec(value int) numeric.Decimal {
	return numeric.MustParse(strconv.Itoa(value))
}
