package models

import (
	"context"
	"crypto/sha1"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

var Days = []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}

var HalalStatuses = []string{"certified", "muslim_friendly", "no_pork_no_lard", "not_stated"}

const DefaultTimezone = "Asia/Kuala_Lumpur"

type DayHours struct {
	Closed bool    `json:"closed"`
	Open   *string `json:"open"`
	Close  *string `json:"close"`
}

type BusinessProfile struct {
	KnowledgeHooks    `db:"-" json:"-"`
	ID                int64                         `json:"id"`
	Name              string                        `json:"name"`
	Phone             *string                       `json:"phone"`
	Address           *string                       `json:"address"`
	Currency          string                        `json:"currency" db:",default"`
	ServiceMode       string                        `json:"service_mode" db:",default"`
	ServiceChargeRate numeric.Decimal               `json:"service_charge_rate" db:",default"`
	TaxRate           numeric.Decimal               `json:"tax_rate" db:",default"`
	PaymentQRPath     *string                       `json:"-" db:"payment_qr_path"`
	BrandColor        string                        `json:"brand_color" db:",default"`
	LogoPath          *string                       `json:"-"`
	Timezone          string                        `json:"timezone" db:",default"`
	OpeningHours      *db.JSON[map[string]DayHours] `json:"opening_hours"`
	HalalStatus       string                        `json:"halal_status" db:",default"`
	HalalNote         *string                       `json:"halal_note"`
	About             *string                       `json:"about"`
	CreatedAt         time.Time                     `json:"-"`
	UpdatedAt         time.Time                     `json:"-"`
}

// FindBusinessProfile returns the single profile row (id 1), or nil when none exists.
func FindBusinessProfile(ctx context.Context) (*BusinessProfile, error) {
	profile, err := model.Find[BusinessProfile](ctx, 1)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &profile, nil
}

func (p BusinessProfile) LogoVersion() *string {
	if p.LogoPath == nil {
		return nil
	}
	return new(fmt.Sprintf("%x", sha1.Sum([]byte(*p.LogoPath))))
}

func BusinessLocation(profile *BusinessProfile) *time.Location {
	if profile != nil {
		return profile.Location()
	}
	return (BusinessProfile{}).Location()
}

func (p BusinessProfile) Location() *time.Location {
	if p.Timezone != "" {
		if location, err := time.LoadLocation(p.Timezone); err == nil {
			return location
		}
	}

	location, err := time.LoadLocation(DefaultTimezone)
	if err != nil {
		return time.UTC
	}

	return location
}

func (p BusinessProfile) LocalNow() time.Time {
	return time.Now().In(p.Location())
}

// HoursOn returns the opening hours for the weekday of local, with ok false when closed or unset.
func (p BusinessProfile) HoursOn(local time.Time) (open, close string, ok bool) {
	if p.OpeningHours == nil {
		return "", "", false
	}

	day, found := p.OpeningHours.V[strings.ToLower(local.Weekday().String()[:3])]
	if !found || day.Closed || day.Open == nil || day.Close == nil || *day.Open == "" || *day.Close == "" {
		return "", "", false
	}

	return *day.Open, *day.Close, true
}

func (p BusinessProfile) IsOpenAt(local time.Time) bool {
	open, close, ok := p.HoursOn(local)
	if !ok {
		return false
	}

	clock := local.Format("15:04")

	return clock >= open && clock < close
}

func (p BusinessProfile) HoursSummary() string {
	if p.OpeningHours == nil || len(p.OpeningHours.V) == 0 {
		return "Opening hours have not been set."
	}

	names := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}
	lines := make([]string, 0, len(Days))
	for i, key := range Days {
		day, found := p.OpeningHours.V[key]
		if !found || day.Closed || day.Open == nil || *day.Open == "" {
			lines = append(lines, names[i]+": closed")
			continue
		}

		closing := ""
		if day.Close != nil {
			closing = *day.Close
		}
		lines = append(lines, names[i]+": "+*day.Open+" to "+closing)
	}

	return strings.Join(lines, "\n")
}

func (p BusinessProfile) HalalSummary() string {
	var summary string
	switch p.HalalStatus {
	case "certified":
		summary = "The restaurant is halal certified."
	case "muslim_friendly":
		summary = "The restaurant is Muslim-friendly (no pork and no lard) but is not halal certified."
	case "no_pork_no_lard":
		summary = "The restaurant serves no pork and no lard. It is not halal certified."
	default:
		summary = "The restaurant has not stated its halal status. Customers should ask staff directly."
	}

	if p.HalalNote != nil && *p.HalalNote != "" {
		return summary + " Owner note: " + *p.HalalNote
	}

	return summary
}
