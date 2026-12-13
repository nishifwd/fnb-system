package menucategories

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

type Category struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	SortOrder int64  `json:"sort_order"`
	IsActive  bool   `json:"is_active"`
}

type CategoryForm struct {
	Name      string                      `json:"name"`
	SortOrder validation.Sometimes[int64] `json:"sort_order"`
	IsActive  *bool                       `json:"is_active"`
	category  *models.MenuCategory
}

func (f *CategoryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255), model.Unique[models.MenuCategory]().Ignore(f.category)),
		rule.Field(&f.SortOrder, rule.Min(0)),
		rule.Field(&f.IsActive, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	categories, err := model.Query[models.MenuCategory]().OrderBy("sort_order").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	resources := make([]Category, 0, len(categories))
	for _, category := range categories {
		resources = append(resources, resource(category))
	}

	return support.Data(resources)
}

func Store(r *web.Request) *web.Response {
	var form CategoryForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sortOrder, ok := form.SortOrder.Get()
	if !ok {
		next, err := nextSortOrder(r)
		if err != nil {
			return web.Fail(err)
		}
		sortOrder = next
	}

	category := models.MenuCategory{Name: form.Name, SortOrder: sortOrder, IsActive: *form.IsActive}
	if err := model.Create(r, &category); err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(resource(category))
}

func Show(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.MenuCategory](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(resource(category))
}

func Update(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.MenuCategory](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	form := CategoryForm{category: &category}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	sortOrder, ok := form.SortOrder.Get()
	if !ok {
		sortOrder = category.SortOrder
	}

	err = model.Update(r, &category, db.Values{
		"name":       form.Name,
		"sort_order": sortOrder,
		"is_active":  *form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(resource(category))
}

func Destroy(r *web.Request) *web.Response {
	category, err := model.FromRoute[models.MenuCategory](r, "category")
	if err != nil {
		return web.Fail(err)
	}

	hasItems, err := model.Query[models.MenuItem]().WhereEq("menu_category_id", category.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if hasItems {
		return web.Abortf(409, "Remove the category items first.")
	}

	if err := model.Delete(r, &category); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func nextSortOrder(r *web.Request) (int64, error) {
	highest, err := model.Query[models.MenuCategory]().Max[*int64](r, "sort_order")
	if err != nil {
		return 0, err
	}
	if highest == nil {
		return 0, nil
	}

	return *highest + 1, nil
}

func resource(category models.MenuCategory) Category {
	return Category{ID: category.ID, Name: category.Name, SortOrder: category.SortOrder, IsActive: category.IsActive}
}
