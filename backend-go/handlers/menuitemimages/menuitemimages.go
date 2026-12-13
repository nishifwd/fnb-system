package menuitemimages

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/handlers/menuitems"
	"app/models"
	"app/support"
)

const directory = "menu-item-images"

type NewImage struct {
	Image *web.Upload `json:"image"`
}

func (f *NewImage) Rules() validation.Rules {
	return validation.For(f,
		support.ImageRules(&f.Image),
	)
}

func Show(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	if item.ImagePath == nil || *item.ImagePath == "" {
		return web.Abort(404)
	}

	disk := storage.Use("local")
	exists, err := disk.Exists(r, *item.ImagePath)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Abort(404)
	}

	return web.DiskFile(disk, *item.ImagePath).
		WithHeader("Cache-Control", "no-store").
		WithHeader("X-Content-Type-Options", "nosniff")
}

func Store(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewImage]()
	if err != nil {
		return web.Fail(err)
	}

	disk := storage.Use("local")
	path, err := form.Image.Store(r, disk, directory)
	if err != nil {
		return web.Fail(err)
	}

	previous := item.ImagePath
	if err := model.Update(r, &item, db.Values{"image_path": path}); err != nil {
		return web.Fail(err)
	}
	if previous != nil {
		if err := disk.Delete(r, *previous); err != nil {
			return web.Fail(err)
		}
	}

	return support.Data(menuitems.Resource(item))
}

func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	previous := item.ImagePath
	if err := model.Update(r, &item, db.Values{"image_path": nil}); err != nil {
		return web.Fail(err)
	}
	if previous != nil {
		if err := storage.Use("local").Delete(r, *previous); err != nil {
			return web.Fail(err)
		}
	}

	return web.NoContent()
}
