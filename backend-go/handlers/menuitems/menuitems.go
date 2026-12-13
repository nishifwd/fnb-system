package menuitems

import (
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

type Item struct {
	ID             int64                `json:"id"`
	MenuCategoryID int64                `json:"menu_category_id"`
	Name           string               `json:"name"`
	Description    *string              `json:"description"`
	ImageURL       *string              `json:"image_url"`
	Price          numeric.Decimal      `json:"price"`
	IsAvailable    bool                 `json:"is_available"`
	IsDrink        bool                 `json:"is_drink"`
	DrinkOptions   *models.DrinkOptions `json:"drink_options"`
	SortOrder      int64                `json:"sort_order"`
}

type DrinkOptionsForm struct {
	Temperature *bool    `json:"temperature"`
	Sugar       *bool    `json:"sugar"`
	Ice         *bool    `json:"ice"`
	Sizes       []string `json:"sizes"`
}

func (f *DrinkOptionsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Sizes, rule.Max(3), rule.Each(rule.In("small", "standard", "large"), rule.Distinct)),
	)
}

type ItemForm struct {
	MenuCategoryID int64                       `json:"menu_category_id"`
	Name           string                      `json:"name"`
	Description    *string                     `json:"description"`
	Price          numeric.Decimal             `json:"price"`
	IsAvailable    *bool                       `json:"is_available"`
	IsDrink        *bool                       `json:"is_drink"`
	DrinkOptions   *DrinkOptionsForm           `json:"drink_options"`
	SortOrder      validation.Sometimes[int64] `json:"sort_order"`
}

func (f *ItemForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MenuCategoryID, rule.Required, model.Exists[models.MenuCategory]()),
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Description, rule.Max(2000)),
		rule.Field(&f.Price, rule.Required, rule.Min(0), rule.Max(99999999.99)),
		rule.Field(&f.IsAvailable, rule.Required),
		rule.Field(&f.IsDrink, rule.Required),
		rule.Field(&f.SortOrder, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	items, err := model.Query[models.MenuItem]().
		OrderBy("menu_category_id").OrderBy("sort_order").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	resources := make([]Item, 0, len(items))
	for _, item := range items {
		resources = append(resources, Resource(item))
	}

	return support.Data(resources)
}

func Store(r *web.Request) *web.Response {
	var form ItemForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if invalid := form.invalidDrinkOptions(r); invalid != nil {
		return invalid
	}

	sortOrder, err := form.sortOrder(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	item := models.MenuItem{
		MenuCategoryID: form.MenuCategoryID,
		Name:           form.Name,
		Description:    form.Description,
		Price:          form.Price.Round(2),
		IsAvailable:    *form.IsAvailable,
		SortOrder:      sortOrder,
		IsDrink:        *form.IsDrink,
		DrinkOptions:   form.drinkOptions(),
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(Resource(item))
}

func Show(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(Resource(item))
}

func Update(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	var form ItemForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	if invalid := form.invalidDrinkOptions(r); invalid != nil {
		return invalid
	}

	values, err := form.values(r, &item)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &item, values); err != nil {
		return web.Fail(err)
	}

	return support.Data(Resource(item))
}

func Destroy(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.MenuItem](r, "item")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &item); err != nil {
		return web.Fail(err)
	}
	if item.ImagePath != nil {
		if err := storage.Use("local").Delete(r, *item.ImagePath); err != nil {
			return web.Fail(err)
		}
	}

	return web.NoContent()
}

func (f *ItemForm) values(r *web.Request, existing *models.MenuItem) (db.Values, error) {
	sortOrder, err := f.sortOrder(r, existing)
	if err != nil {
		return nil, err
	}

	return db.Values{
		"menu_category_id": f.MenuCategoryID,
		"name":             f.Name,
		"description":      f.Description,
		"price":            f.Price.Round(2),
		"is_available":     *f.IsAvailable,
		"is_drink":         *f.IsDrink,
		"drink_options":    f.drinkOptions(),
		"sort_order":       sortOrder,
	}, nil
}

func (f *ItemForm) sortOrder(r *web.Request, existing *models.MenuItem) (int64, error) {
	if sortOrder, ok := f.SortOrder.Get(); ok {
		return sortOrder, nil
	}
	if existing != nil && existing.MenuCategoryID == f.MenuCategoryID {
		return existing.SortOrder, nil
	}

	highest, err := model.Query[models.MenuItem]().
		WhereEq("menu_category_id", f.MenuCategoryID).Max[*int64](r, "sort_order")
	if err != nil {
		return 0, err
	}
	if highest == nil {
		return 0, nil
	}

	return *highest + 1, nil
}

func (f *ItemForm) invalidDrinkOptions(r *web.Request) *web.Response {
	options := f.DrinkOptions
	if options == nil {
		return nil
	}

	if hasUnexpectedKeys(r) {
		return web.Invalid("drink_options", "The drink options field must not contain unexpected keys.")
	}
	if !*f.IsDrink && (options.Temperature != nil || options.Sugar != nil || options.Ice != nil || options.Sizes != nil) {
		return web.Invalid("drink_options", "Drink options are only available for drinks.")
	}

	return nil
}

func hasUnexpectedKeys(r *web.Request) bool {
	body, err := r.JSON[struct {
		DrinkOptions map[string]any `json:"drink_options"`
	}]()
	if err != nil {
		return false
	}

	for key := range body.DrinkOptions {
		if !slices.Contains([]string{"temperature", "sugar", "ice", "sizes"}, key) {
			return true
		}
	}

	return false
}

func (f *ItemForm) drinkOptions() *db.JSON[models.DrinkOptions] {
	if !*f.IsDrink {
		return nil
	}

	options := f.DrinkOptions
	if options == nil {
		options = &DrinkOptionsForm{}
	}

	sizes := []string{"standard"}
	for _, size := range options.Sizes {
		if !slices.Contains(sizes, size) {
			sizes = append(sizes, size)
		}
	}

	return &db.JSON[models.DrinkOptions]{V: models.DrinkOptions{
		Temperature: options.Temperature != nil && *options.Temperature,
		Sugar:       options.Sugar != nil && *options.Sugar,
		Ice:         options.Ice != nil && *options.Ice,
		Sizes:       sizes,
	}}
}

func Resource(item models.MenuItem) Item {
	resource := Item{
		ID:             item.ID,
		MenuCategoryID: item.MenuCategoryID,
		Name:           item.Name,
		Description:    item.Description,
		ImageURL:       item.ImageURL(),
		Price:          item.Price.Round(2),
		IsAvailable:    item.IsAvailable,
		IsDrink:        item.IsDrink,
		SortOrder:      item.SortOrder,
	}
	if item.DrinkOptions != nil {
		resource.DrinkOptions = &item.DrinkOptions.V
	}

	return resource
}
