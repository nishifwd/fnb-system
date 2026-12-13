package customercatalog

import (
	"go.laravel.com/web"

	"app/ordering"
	"app/support"
)

type tableState struct {
	Label     string `json:"label"`
	VisitOpen bool   `json:"visit_open"`
}

type response struct {
	BusinessName string               `json:"business_name"`
	Table        tableState           `json:"table"`
	Currency     string               `json:"currency"`
	Menu         []ordering.MenuEntry `json:"menu"`
}

func Show(r *web.Request) *web.Response {
	table, err := ordering.CustomerTable(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	business, err := ordering.Business(r)
	if err != nil {
		return web.Fail(err)
	}
	menu, err := ordering.OrderableMenu(r)
	if err != nil {
		return web.Fail(err)
	}

	name := ordering.DefaultBusinessName
	if business != nil {
		name = business.Name
	}

	return support.Data(response{
		BusinessName: name,
		Table:        tableState{Label: table.Label, VisitOpen: table.ActiveVisitID != nil},
		Currency:     ordering.CurrencyOf(business),
		Menu:         menu,
	})
}
