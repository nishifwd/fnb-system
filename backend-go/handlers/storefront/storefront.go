package storefront

import (
	"errors"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/popularity"
	"app/support"
)

var dayLabels = []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

var halalLabels = map[string]string{
	"certified":       "Halal certified",
	"muslim_friendly": "Muslim-friendly",
	"no_pork_no_lard": "No pork, no lard",
}

type storeItem struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Price       any     `json:"price"`
	ImageURL    *string `json:"image_url"`
	IsDrink     bool    `json:"is_drink"`
}

type storeCategory struct {
	Name  string      `json:"name"`
	Items []storeItem `json:"items"`
}

type storeDay struct {
	Day   string  `json:"day"`
	Label string  `json:"label"`
	Open  *string `json:"open"`
	Close *string `json:"close"`
}

type halal struct {
	Label *string `json:"label"`
	Note  *string `json:"note"`
}

type store struct {
	Name            string          `json:"name"`
	About           *string         `json:"about"`
	Phone           *string         `json:"phone"`
	Address         *string         `json:"address"`
	Currency        string          `json:"currency"`
	BrandColor      string          `json:"brand_color"`
	LogoURL         *string         `json:"logo_url"`
	Halal           halal           `json:"halal"`
	Hours           []storeDay      `json:"hours"`
	Today           string          `json:"today"`
	LocalTime       string          `json:"local_time"`
	OpenNow         bool            `json:"open_now"`
	StatusText      *string         `json:"status_text"`
	BookingsEnabled bool            `json:"bookings_enabled"`
	BestSellers     []string        `json:"best_sellers"`
	Menu            []storeCategory `json:"menu"`
}

func Show(r *web.Request) *web.Response {
	business, err := models.FindBusinessProfile(r)
	if err != nil {
		return web.Fail(err)
	}

	menu, err := orderableMenu(r)
	if err != nil {
		return web.Fail(err)
	}

	bestSellers, err := popularity.TopItemNames(r, 6, popularity.DefaultDays)
	if err != nil {
		return web.Fail(err)
	}

	page := store{
		Name:        "Our restaurant",
		Currency:    "MYR",
		BrandColor:  "#173e31",
		Hours:       weekHours(business),
		BestSellers: bestSellers,
		Menu:        menu,
	}
	now := date.Now(r)
	if business != nil {
		now = now.In(business.Location())
		fillProfile(&page, business, now)
	} else {
		now = now.In(models.BusinessLocation(nil))
	}
	page.Today = strings.ToLower(now.Weekday().String()[:3])
	page.LocalTime = now.Format("15:04")

	return support.Data(page)
}

func Logo(r *web.Request) *web.Response {
	business, err := models.FindBusinessProfile(r)
	if err != nil {
		return web.Fail(err)
	}
	if business == nil || business.LogoPath == nil || *business.LogoPath == "" {
		return web.Abort(http.StatusNotFound)
	}

	disk := storage.Use("local")
	exists, err := disk.Exists(r, *business.LogoPath)
	if errors.Is(err, fs.ErrInvalid) || (err == nil && !exists) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskFile(disk, *business.LogoPath).
		WithHeader("Cache-Control", "public, max-age=3600").
		WithHeader("X-Content-Type-Options", "nosniff")
}

func fillProfile(page *store, business *models.BusinessProfile, now time.Time) {
	page.Name = business.Name
	page.About = business.About
	page.Phone = business.Phone
	page.Address = business.Address
	page.Currency = business.Currency
	page.BrandColor = business.BrandColor
	page.Halal = halal{Note: business.HalalNote}
	if label, ok := halalLabels[business.HalalStatus]; ok {
		page.Halal.Label = &label
	}
	if business.LogoPath != nil && *business.LogoPath != "" {
		logo := "/api/v1/customer/store/logo?v=" + *business.LogoVersion()
		page.LogoURL = &logo
	}
	page.OpenNow = business.IsOpenAt(now)
	page.StatusText = statusText(business, now)
	page.BookingsEnabled = business.ServiceMode != "takeaway"
}

func orderableMenu(r *web.Request) ([]storeCategory, error) {
	categories, err := model.Query[models.MenuCategory]().
		WhereEq("is_active", true).
		OrderBy("sort_order").OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	items, err := model.Query[models.MenuItem]().
		WhereEq("is_available", true).
		WhereIn("menu_category_id", model.Keys(categories)).
		OrderBy("sort_order").OrderBy("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	byCategory := map[int64][]storeItem{}
	for _, item := range items {
		byCategory[item.MenuCategoryID] = append(byCategory[item.MenuCategoryID], storeItem{
			ID:          item.ID,
			Name:        item.Name,
			Description: item.Description,
			Price:       item.Price.Round(2),
			ImageURL:    item.ImageURL(),
			IsDrink:     item.IsDrink,
		})
	}

	menu := []storeCategory{}
	for _, category := range categories {
		if items := byCategory[category.ID]; len(items) > 0 {
			menu = append(menu, storeCategory{Name: category.Name, Items: items})
		}
	}

	return menu, nil
}

func weekHours(business *models.BusinessProfile) []storeDay {
	week := make([]storeDay, 0, len(models.Days))
	for i, day := range models.Days {
		entry := storeDay{Day: day, Label: dayLabels[i]}
		if business != nil && business.OpeningHours != nil {
			if hours, ok := business.OpeningHours.V[day]; ok && !hours.Closed && hours.Open != nil {
				entry.Open = hours.Open
				if *hours.Open != "" && hours.Close != nil && *hours.Close != "" {
					entry.Close = hours.Close
				}
			}
		}
		week = append(week, entry)
	}

	return week
}

// statusText is a short line such as "Open now · closes 22:00" or "Closed · opens Tuesday 10:00".
func statusText(business *models.BusinessProfile, now time.Time) *string {
	if business.OpeningHours == nil || len(business.OpeningHours.V) == 0 {
		return nil
	}

	var text string
	switch open, closing, ok := business.HoursOn(now); {
	case business.IsOpenAt(now):
		text = "Open now · closes " + closing
	case ok && now.Format("15:04") < open:
		text = "Closed · opens today " + open
	default:
		text = nextOpening(business, now)
	}

	return &text
}

func nextOpening(business *models.BusinessProfile, now time.Time) string {
	for offset := 1; offset <= 7; offset++ {
		day := now.AddDate(0, 0, offset)
		if open, _, ok := business.HoursOn(day); ok {
			when := day.Format("Monday")
			if offset == 1 {
				when = "tomorrow"
			}

			return "Closed · opens " + when + " " + open
		}
	}

	return "Closed"
}
