package catalog

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/floor"
	"app/models"
	"app/ordering"
	"app/support"
)

type table struct {
	ID          int64           `json:"id"`
	Label       string          `json:"label"`
	Area        string          `json:"area"`
	FloorAreaID *int64          `json:"floor_area_id"`
	Shape       string          `json:"shape"`
	Capacity    int64           `json:"capacity"`
	Rotation    int64           `json:"rotation"`
	PositionX   numeric.Decimal `json:"position_x"`
	PositionY   numeric.Decimal `json:"position_y"`
	Visit       *visit          `json:"visit"`
}

type visit struct {
	ID int64 `json:"id"`
	// Paid is true once the visit has orders and every one of them is paid, so staff can tell a table that
	// still owes money from one whose guests have settled and are just finishing up.
	Paid bool `json:"paid"`
}

type response struct {
	Tables      []table              `json:"tables"`
	Areas       []floor.AreaResource `json:"areas"`
	Layout      floor.LayoutResource `json:"layout"`
	Menu        []ordering.MenuEntry `json:"menu"`
	Currency    string               `json:"currency"`
	ServiceMode string               `json:"service_mode"`
}

// Show returns everything staff need to take an order: the floor, the orderable menu and the service mode.
func Show(r *web.Request) *web.Response {
	business, err := ordering.Business(r)
	if err != nil {
		return web.Fail(err)
	}
	areas, err := model.Query[models.FloorArea]().OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	tables, err := model.Query[models.DiningTable]().OrderBy("label").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	entrance, err := entranceLayout(r)
	if err != nil {
		return web.Fail(err)
	}
	paid, err := paidVisits(r, tables)
	if err != nil {
		return web.Fail(err)
	}
	menu, err := ordering.OrderableMenu(r)
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(response{
		Tables:      tableViews(tables, areas, paid),
		Areas:       floor.Areas(areas),
		Layout:      entrance,
		Menu:        menu,
		Currency:    ordering.CurrencyOf(business),
		ServiceMode: ordering.ServiceModeOf(business),
	})
}

func tableViews(tables []models.DiningTable, areas []models.FloorArea, paid map[int64]bool) []table {
	names := make(map[int64]string, len(areas))
	for _, floorArea := range areas {
		names[floorArea.ID] = floorArea.Name
	}

	views := make([]table, 0, len(tables))
	for _, diningTable := range tables {
		view := table{
			ID:          diningTable.ID,
			Label:       diningTable.Label,
			Area:        "Unassigned",
			FloorAreaID: diningTable.FloorAreaID,
			Shape:       diningTable.Shape,
			Capacity:    diningTable.Capacity,
			Rotation:    diningTable.Rotation,
			PositionX:   diningTable.PositionX.Round(2),
			PositionY:   diningTable.PositionY.Round(2),
		}
		if diningTable.FloorAreaID != nil {
			if name, ok := names[*diningTable.FloorAreaID]; ok {
				view.Area = name
			}
		}
		if diningTable.ActiveVisitID != nil {
			view.Visit = &visit{ID: *diningTable.ActiveVisitID, Paid: paid[*diningTable.ActiveVisitID]}
		}
		views = append(views, view)
	}

	return views
}

func entranceLayout(r *web.Request) (floor.LayoutResource, error) {
	layout, err := floor.CurrentLayout(r)
	if err != nil {
		return floor.LayoutResource{}, err
	}
	return floor.Layout(layout), nil
}

// paidVisits lists the open visits that have orders, all of them paid.
func paidVisits(ctx context.Context, tables []models.DiningTable) (map[int64]bool, error) {
	var visitIDs []int64
	for _, diningTable := range tables {
		if diningTable.ActiveVisitID != nil {
			visitIDs = append(visitIDs, *diningTable.ActiveVisitID)
		}
	}
	paid := make(map[int64]bool, len(visitIDs))
	if len(visitIDs) == 0 {
		return paid, nil
	}

	orders, err := model.Query[models.Order]().WhereIn("table_visit_id", visitIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, order := range orders {
		visitID := *order.TableVisitID
		settled := order.PaidAt != nil
		if known, seen := paid[visitID]; seen {
			settled = known && settled
		}
		paid[visitID] = settled
	}

	return paid, nil
}
