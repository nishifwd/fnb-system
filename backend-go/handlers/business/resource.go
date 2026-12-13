package business

import (
	"go.laravel.com/numeric"

	"app/models"
)

type Resource struct {
	ID                int64           `json:"id"`
	Name              string          `json:"name"`
	Phone             *string         `json:"phone"`
	Address           *string         `json:"address"`
	Currency          string          `json:"currency"`
	ServiceMode       string          `json:"service_mode"`
	ServiceChargeRate numeric.Decimal `json:"service_charge_rate"`
	TaxRate           numeric.Decimal `json:"tax_rate"`
	BrandColor        string          `json:"brand_color"`
	HasLogo           bool            `json:"has_logo"`
	HasPaymentQR      bool            `json:"has_payment_qr"`
	Timezone          string          `json:"timezone"`
	OpeningHours      any             `json:"opening_hours"`
	HalalStatus       string          `json:"halal_status"`
	HalalNote         *string         `json:"halal_note"`
	About             *string         `json:"about"`
}

func NewResource(profile models.BusinessProfile) Resource {
	resource := Resource{
		ID:                profile.ID,
		Name:              profile.Name,
		Phone:             profile.Phone,
		Address:           profile.Address,
		Currency:          profile.Currency,
		ServiceMode:       profile.ServiceMode,
		ServiceChargeRate: profile.ServiceChargeRate.Round(2),
		TaxRate:           profile.TaxRate.Round(2),
		BrandColor:        profile.BrandColor,
		HasLogo:           profile.LogoPath != nil,
		HasPaymentQR:      profile.PaymentQRPath != nil,
		Timezone:          profile.Timezone,
		HalalStatus:       profile.HalalStatus,
		HalalNote:         profile.HalalNote,
		About:             profile.About,
	}
	if profile.OpeningHours != nil && len(profile.OpeningHours.V) > 0 {
		resource.OpeningHours = profile.OpeningHours.V
	}

	return resource
}

// normalizedHours fills every weekday and returns the first day that is open
// without a valid opening and closing time.
func normalizedHours(hours map[string]OpeningDay) (map[string]models.DayHours, string) {
	normalized := make(map[string]models.DayHours, len(models.Days))
	for _, day := range models.Days {
		entry, found := hours[day]
		if !found {
			entry = OpeningDay{Closed: true}
		}

		if entry.Closed {
			normalized[day] = models.DayHours{Closed: true}
			continue
		}

		if entry.Open == nil || entry.Close == nil || *entry.Open == "" || *entry.Close == "" || *entry.Close <= *entry.Open {
			return nil, day
		}
		normalized[day] = models.DayHours{Open: entry.Open, Close: entry.Close}
	}

	return normalized, ""
}
