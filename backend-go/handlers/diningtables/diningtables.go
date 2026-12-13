package diningtables

import (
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

// A table without a floor area is not on the floor plan: positions are stored relative to an area.
type TableForm struct {
	FloorAreaID *int64          `json:"floor_area_id"`
	Label       string          `json:"label"`
	Capacity    int64           `json:"capacity"`
	Shape       string          `json:"shape"`
	Rotation    int64           `json:"rotation"`
	PositionX   numeric.Decimal `json:"position_x"`
	PositionY   numeric.Decimal `json:"position_y"`
}

func (f *TableForm) Rules(r *web.Request) (validation.Rules, error) {
	unique := model.Unique[models.DiningTable]("label")
	if id, err := r.PathInt("diningTable"); err == nil {
		unique = unique.Ignore(id)
	}

	return validation.For(f,
		rule.Field(&f.FloorAreaID, model.Exists[models.FloorArea]()),
		rule.Field(&f.Label, rule.Required, rule.Max(50), unique),
		rule.Field(&f.Capacity, rule.Required, rule.Between(1, 20)),
		rule.Field(&f.Shape, rule.Required, rule.In("round", "square", "rectangle")),
		rule.Field(&f.Rotation, rule.Required, rule.In(0, 90, 180, 270)),
		rule.Field(&f.PositionX, rule.When(f.FloorAreaID != nil, rule.Required), rule.Between(0, 100)),
		rule.Field(&f.PositionY, rule.When(f.FloorAreaID != nil, rule.Required), rule.Between(0, 100)),
	), nil
}

func Index(r *web.Request) *web.Response {
	tables, err := model.Query[models.DiningTable]().OrderBy("label").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Tables(tables))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[TableForm]()
	if err != nil {
		return web.Fail(err)
	}

	table := models.DiningTable{
		FloorAreaID: form.FloorAreaID,
		Label:       form.Label,
		Capacity:    form.Capacity,
		Shape:       form.Shape,
		Rotation:    form.Rotation,
		PositionX:   form.PositionX,
		PositionY:   form.PositionY,
	}
	if err := model.Create(r, &table); err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(floor.Table(table))
}

func Show(r *web.Request) *web.Response {
	table, err := model.FromRoute[models.DiningTable](r, "diningTable")
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Table(table))
}

func Update(r *web.Request) *web.Response {
	table, err := model.FromRoute[models.DiningTable](r, "diningTable")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[TableForm]()
	if err != nil {
		return web.Fail(err)
	}

	var areaID any
	if form.FloorAreaID != nil {
		areaID = *form.FloorAreaID
	}

	err = model.Update(r, &table, db.Values{
		"floor_area_id": areaID,
		"label":         form.Label,
		"capacity":      form.Capacity,
		"shape":         form.Shape,
		"rotation":      form.Rotation,
		"position_x":    form.PositionX,
		"position_y":    form.PositionY,
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Table(table))
}

func Destroy(r *web.Request) *web.Response {
	table, err := model.FromRoute[models.DiningTable](r, "diningTable")
	if err != nil {
		return web.Fail(err)
	}

	hasOrders, err := model.Query[models.Order]().WhereEq("dining_table_id", table.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	hasVisits, err := model.Query[models.TableVisit]().WhereEq("dining_table_id", table.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasOrders || hasVisits {
		return web.Abortf(http.StatusConflict, "This table has visit or order history and cannot be deleted.")
	}

	if err := model.Delete(r, &table); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
