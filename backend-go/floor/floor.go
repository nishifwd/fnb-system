package floor

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

const layoutID = 1

type AreaResource struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	SortOrder int64           `json:"sort_order"`
	PositionX numeric.Decimal `json:"position_x"`
	PositionY numeric.Decimal `json:"position_y"`
	Width     numeric.Decimal `json:"width"`
	Height    numeric.Decimal `json:"height"`
}

type LayoutResource struct {
	EntranceX numeric.Decimal `json:"entrance_x"`
	EntranceY numeric.Decimal `json:"entrance_y"`
}

type TableResource struct {
	ID          int64           `json:"id"`
	FloorAreaID *int64          `json:"floor_area_id"`
	Label       string          `json:"label"`
	Capacity    int64           `json:"capacity"`
	Shape       string          `json:"shape"`
	Rotation    int64           `json:"rotation"`
	PositionX   numeric.Decimal `json:"position_x"`
	PositionY   numeric.Decimal `json:"position_y"`
	QREnabled   bool            `json:"qr_enabled"`
	QRToken     *string         `json:"qr_token"`
}

func Area(area models.FloorArea) AreaResource {
	return AreaResource{
		ID:        area.ID,
		Name:      area.Name,
		SortOrder: area.SortOrder,
		PositionX: area.PositionX.Round(2),
		PositionY: area.PositionY.Round(2),
		Width:     area.Width.Round(2),
		Height:    area.Height.Round(2),
	}
}

func Areas(areas []models.FloorArea) []AreaResource {
	resources := make([]AreaResource, len(areas))
	for i, area := range areas {
		resources[i] = Area(area)
	}

	return resources
}

func Layout(layout models.FloorLayout) LayoutResource {
	return LayoutResource{
		EntranceX: layout.EntranceX.Round(2),
		EntranceY: layout.EntranceY.Round(2),
	}
}

func Table(table models.DiningTable) TableResource {
	return TableResource{
		ID:          table.ID,
		FloorAreaID: table.FloorAreaID,
		Label:       table.Label,
		Capacity:    table.Capacity,
		Shape:       table.Shape,
		Rotation:    table.Rotation,
		PositionX:   table.PositionX.Round(2),
		PositionY:   table.PositionY.Round(2),
		QREnabled:   table.QREnabled,
		QRToken:     table.QRToken,
	}
}

func Tables(tables []models.DiningTable) []TableResource {
	resources := make([]TableResource, len(tables))
	for i, table := range tables {
		resources[i] = Table(table)
	}

	return resources
}

// CurrentLayout returns the single floor layout row, creating it on first use.
func CurrentLayout(ctx context.Context) (models.FloorLayout, error) {
	layout, _, err := model.FirstOrCreate[models.FloorLayout](ctx, db.Values{"id": layoutID}, nil)

	return layout, err
}
