package tableqrrotations

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"app/floor"
	"app/models"
	"app/support"
)

func Store(r *web.Request) *web.Response {
	table, err := model.FromRoute[models.DiningTable](r, "diningTable")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &table, db.Values{"qr_token": str.Random(models.QRTokenLength)}); err != nil {
		return web.Fail(err)
	}

	return support.Data(floor.Table(table))
}
