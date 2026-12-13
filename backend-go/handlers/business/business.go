package business

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

const profileID = 1

type OpeningDay struct {
	Closed bool    `json:"closed"`
	Open   *string `json:"open"`
	Close  *string `json:"close"`
}

func (d *OpeningDay) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.Closed, rule.Required),
		rule.Field(&d.Open, rule.DateFormat("15:04")),
		rule.Field(&d.Close, rule.DateFormat("15:04")),
	)
}

type ProfileForm struct {
	Name              string                                       `json:"name"`
	Phone             validation.Sometimes[*string]                `json:"phone"`
	Address           validation.Sometimes[*string]                `json:"address"`
	Currency          string                                       `json:"currency"`
	ServiceMode       string                                       `json:"service_mode"`
	ServiceChargeRate validation.Sometimes[numeric.Decimal]        `json:"service_charge_rate"`
	TaxRate           validation.Sometimes[numeric.Decimal]        `json:"tax_rate"`
	BrandColor        validation.Sometimes[string]                 `json:"brand_color"`
	Timezone          validation.Sometimes[string]                 `json:"timezone"`
	OpeningHours      validation.Sometimes[*map[string]OpeningDay] `json:"opening_hours"`
	HalalStatus       validation.Sometimes[string]                 `json:"halal_status"`
	HalalNote         validation.Sometimes[*string]                `json:"halal_note"`
	About             validation.Sometimes[*string]                `json:"about"`
}

func (f *ProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Phone, rule.Max(50)),
		rule.Field(&f.Address, rule.Max(2000)),
		rule.Field(&f.Currency, rule.Required, rule.Regex(`^[A-Z]{3}$`)),
		rule.Field(&f.ServiceMode, rule.Required, rule.In("dine_in", "takeaway", "both")),
		rule.Field(&f.ServiceChargeRate, rule.Required, rule.Between(0, 100), rule.DecimalBetween(0, 2)),
		rule.Field(&f.TaxRate, rule.Required, rule.Between(0, 100), rule.DecimalBetween(0, 2)),
		rule.Field(&f.BrandColor, rule.Required, rule.Regex(`^#[0-9A-Fa-f]{6}$`)),
		rule.Field(&f.Timezone, rule.Required, rule.Timezone),
		rule.Field(&f.OpeningHours, rule.AllowedKeys(models.Days...), rule.Each(rule.AllowedKeys("closed", "open", "close"))),
		rule.Field(&f.HalalStatus, rule.Required, rule.In(models.HalalStatuses...)),
		rule.Field(&f.HalalNote, rule.Max(1000)),
		rule.Field(&f.About, rule.Max(3000)),
	)
}

func Show(r *web.Request) *web.Response {
	profile, err := models.FindBusinessProfile(r)
	if err != nil {
		return web.Fail(err)
	}
	if profile == nil {
		return support.Data(nil)
	}

	return support.Data(NewResource(*profile))
}

func Branding(r *web.Request) *web.Response {
	profile, err := models.FindBusinessProfile(r)
	if err != nil {
		return web.Fail(err)
	}

	branding := map[string]any{"name": "F&B System", "brand_color": "#173e31", "logo_version": nil}
	if profile != nil {
		branding["name"] = profile.Name
		branding["brand_color"] = profile.BrandColor
		branding["logo_version"] = profile.LogoVersion()
	}

	return support.Data(branding)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := db.Values{
		"name":                form.Name,
		"phone":               form.Phone,
		"address":             form.Address,
		"currency":            form.Currency,
		"service_mode":        form.ServiceMode,
		"service_charge_rate": form.ServiceChargeRate,
		"tax_rate":            form.TaxRate,
		"brand_color":         form.BrandColor,
		"timezone":            form.Timezone,
		"halal_status":        form.HalalStatus,
		"halal_note":          form.HalalNote,
		"about":               form.About,
	}
	if hours, present := form.OpeningHours.Get(); present {
		values["opening_hours"] = nil
		if hours != nil {
			normalized, invalidDay := normalizedHours(*hours)
			if invalidDay != "" {
				return web.Invalid("opening_hours."+invalidDay, "Enter an opening time before the closing time, or mark the day as closed.")
			}
			values["opening_hours"] = db.NewJSON(normalized)
		}
	}

	profile, created, err := model.UpdateOrCreate[models.BusinessProfile](r, db.Values{"id": profileID}, values)
	if err != nil {
		return web.Fail(err)
	}

	if created {
		return support.DataCreated(NewResource(profile))
	}

	return support.Data(NewResource(profile))
}
