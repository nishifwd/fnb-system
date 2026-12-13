package floorareas

import (
	"context"
	"net/http"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/floor"
	"app/models"
	"app/support"
)

var (
	fullPlan      = numeric.FromInt(100)
	defaultX      = numeric.FromInt(65)
	defaultY      = numeric.FromInt(0)
	defaultWidth  = numeric.FromInt(35)
	defaultHeight = numeric.FromInt(100)
)

type AreaForm struct {
	Name      string                                `json:"name"`
	SortOrder int64                                 `json:"sort_order"`
	PositionX validation.Sometimes[numeric.Decimal] `json:"position_x"`
	PositionY validation.Sometimes[numeric.Decimal] `json:"position_y"`
	Width     validation.Sometimes[numeric.Decimal] `json:"width"`
	Height    validation.Sometimes[numeric.Decimal] `json:"height"`
}

func (f *AreaForm) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.FloorArea]("name")
	if id, err := r.PathInt("floorArea"); err == nil {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), unique),
		rule.Field(&f.SortOrder, rule.Required, rule.Min(0)),
		rule.Field(&f.PositionX, rule.Between(0, 90)),
		rule.Field(&f.PositionY, rule.Between(0, 90)),
		rule.Field(&f.Width, rule.Between(10, 100)),
		rule.Field(&f.Height, rule.Between(10, 100)),
	), nil
}

func Index(r *web.Request) *web.Response {
	areas, err := model.Query[models.FloorArea]().OrderBy("sort_order").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Areas(areas))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[AreaForm]()
	if err != nil {
		return web.Fail(err)
	}

	defaults := models.FloorArea{PositionX: defaultX, PositionY: defaultY, Width: defaultWidth, Height: defaultHeight}
	if !form.fits(defaults) {
		return outsidePlan()
	}

	area := models.FloorArea{
		Name:      form.Name,
		SortOrder: form.SortOrder,
		PositionX: pick(form.PositionX, defaultX),
		PositionY: pick(form.PositionY, defaultY),
		Width:     pick(form.Width, defaultWidth),
		Height:    pick(form.Height, defaultHeight),
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := narrowLoneFullWidthArea(ctx, area); err != nil {
			return err
		}

		return model.Create(ctx, &area)
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(floor.Area(area))
}

func Show(r *web.Request) *web.Response {
	area, err := model.FromRoute[models.FloorArea](r, "floorArea")
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Area(area))
}

func Update(r *web.Request) *web.Response {
	area, err := model.FromRoute[models.FloorArea](r, "floorArea")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AreaForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !form.fits(area) {
		return outsidePlan()
	}

	err = model.Update(r, &area, db.Values{
		"name":       form.Name,
		"sort_order": form.SortOrder,
		"position_x": form.PositionX,
		"position_y": form.PositionY,
		"width":      form.Width,
		"height":     form.Height,
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Area(area))
}

func Destroy(r *web.Request) *web.Response {
	area, err := model.FromRoute[models.FloorArea](r, "floorArea")
	if err != nil {
		return web.Fail(err)
	}

	areas, err := model.Query[models.FloorArea]().Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if areas == 1 {
		return web.Abortf(http.StatusConflict, "Keep at least one floor area.")
	}

	hasTables, err := model.Query[models.DiningTable]().WhereEq("floor_area_id", area.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasTables {
		return web.Abortf(http.StatusConflict, "Move or remove the area tables first.")
	}

	if err := model.Delete(r, &area); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func outsidePlan() *web.Response {
	return web.Invalid("position_x", "The area must fit inside the floor plan.")
}

func (f *AreaForm) fits(current models.FloorArea) bool {
	x := pick(f.PositionX, current.PositionX)
	y := pick(f.PositionY, current.PositionY)
	width := pick(f.Width, current.Width)
	height := pick(f.Height, current.Height)

	return x.Add(width).Cmp(fullPlan) <= 0 && y.Add(height).Cmp(fullPlan) <= 0
}

func pick(field validation.Sometimes[numeric.Decimal], fallback numeric.Decimal) numeric.Decimal {
	if value, sent := field.Get(); sent {
		return value
	}

	return fallback
}

// A lone full-width area makes room for the first area placed beside it.
func narrowLoneFullWidthArea(ctx context.Context, incoming models.FloorArea) error {
	areas, err := model.Query[models.FloorArea]().Get(ctx)
	if err != nil || len(areas) != 1 {
		return err
	}

	existing := areas[0]
	if existing.Width.Cmp(fullPlan) == 0 && incoming.PositionX.Cmp(defaultX) == 0 && incoming.Width.Cmp(defaultWidth) == 0 {
		return model.Update(ctx, &existing, db.Values{"width": defaultX})
	}

	return nil
}
