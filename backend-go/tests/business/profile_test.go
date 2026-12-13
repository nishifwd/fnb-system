package business_test

import (
	"context"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func ptr(value string) *string { return &value }

func profileWithHours() models.BusinessProfile {
	hours := db.NewJSON(map[string]models.DayHours{
		"mon": {Open: ptr("09:00"), Close: ptr("18:00")},
		"tue": {Closed: true},
		"wed": {Open: ptr("10:00"), Close: ptr("22:30")},
	})

	return models.BusinessProfile{Timezone: "Asia/Kuala_Lumpur", OpeningHours: &hours}
}

func TestOpeningHoursHelpers(t *testing.T) {
	profile := profileWithHours()
	monday := time.Date(2026, 10, 12, 9, 0, 0, 0, profile.Location())

	open, closing, ok := profile.HoursOn(monday)
	if !ok || open != "09:00" || closing != "18:00" {
		t.Errorf("monday hours were %q %q %v", open, closing, ok)
	}
	if _, _, ok := profile.HoursOn(monday.AddDate(0, 0, 1)); ok {
		t.Error("a closed day reported hours")
	}
	if _, _, ok := profile.HoursOn(monday.AddDate(0, 0, 3)); ok {
		t.Error("a day without hours reported hours")
	}

	for moment, want := range map[string]bool{"08:59": false, "09:00": true, "17:59": true, "18:00": false} {
		local, _ := time.ParseInLocation("2006-01-02 15:04", "2026-10-12 "+moment, profile.Location())
		if got := profile.IsOpenAt(local); got != want {
			t.Errorf("open at %s was %v, want %v", moment, got, want)
		}
	}
	if (models.BusinessProfile{}).IsOpenAt(monday) {
		t.Error("a profile without hours was open")
	}
}

func TestLocationFallsBackToTheDefaultTimezone(t *testing.T) {
	if got := (models.BusinessProfile{Timezone: "Asia/Singapore"}).Location().String(); got != "Asia/Singapore" {
		t.Errorf("location was %s", got)
	}
	for _, timezone := range []string{"", "Not/AZone"} {
		if got := (models.BusinessProfile{Timezone: timezone}).Location().String(); got != models.DefaultTimezone {
			t.Errorf("location for %q was %s", timezone, got)
		}
	}

	local := (models.BusinessProfile{Timezone: "Asia/Kuala_Lumpur"}).LocalNow()
	if _, offset := local.Zone(); offset != 8*3600 {
		t.Errorf("local now had offset %d", offset)
	}
}

func TestHoursSummary(t *testing.T) {
	if got := (models.BusinessProfile{}).HoursSummary(); got != "Opening hours have not been set." {
		t.Errorf("summary was %q", got)
	}

	want := "Monday: 09:00 to 18:00\nTuesday: closed\nWednesday: 10:00 to 22:30\nThursday: closed\nFriday: closed\nSaturday: closed\nSunday: closed"
	if got := profileWithHours().HoursSummary(); got != want {
		t.Errorf("summary was %q", got)
	}
}

func TestHalalSummary(t *testing.T) {
	cases := map[string]string{
		"certified":       "The restaurant is halal certified.",
		"muslim_friendly": "The restaurant is Muslim-friendly (no pork and no lard) but is not halal certified.",
		"no_pork_no_lard": "The restaurant serves no pork and no lard. It is not halal certified.",
		"not_stated":      "The restaurant has not stated its halal status. Customers should ask staff directly.",
	}
	for status, want := range cases {
		if got := (models.BusinessProfile{HalalStatus: status}).HalalSummary(); got != want {
			t.Errorf("%s summary was %q", status, got)
		}
	}

	noted := models.BusinessProfile{HalalStatus: "certified", HalalNote: ptr("Ask about the fryer.")}
	if got := noted.HalalSummary(); got != "The restaurant is halal certified. Owner note: Ask about the fryer." {
		t.Errorf("noted summary was %q", got)
	}
}

func TestFindBusinessProfile(t *testing.T) {
	client := tests.New(t)
	var ctx context.Context = client.Context()

	if profile, err := models.FindBusinessProfile(ctx); err != nil || profile != nil {
		t.Fatalf("expected no profile, got %v %v", profile, err)
	}

	created := client.Create(factories.BusinessProfile)
	profile, err := models.FindBusinessProfile(ctx)
	if err != nil || profile == nil || profile.ID != 1 || profile.Name != created.Name {
		t.Fatalf("unexpected profile %v %v", profile, err)
	}
}
