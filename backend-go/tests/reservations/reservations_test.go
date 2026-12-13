package reservations_test

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/booking"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// Wednesday 11 November 2026, 10:00 in Kuala Lumpur.
func bookingClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	client.TravelTo(at("2026-11-11 02:00:00"))

	open := hours("10:00", "22:00")
	createBusiness(t, client, func(business *models.BusinessProfile) {
		business.OpeningHours = weekHours(map[string]models.DayHours{
			"mon": closedDay(), "tue": open, "wed": open, "thu": open, "fri": open, "sat": open, "sun": open,
		})
	})
	createTable(t, client, "A", 2)
	createTable(t, client, "B", 4)

	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))

	return client.ActingAs(&waiter)
}

func reservation(overrides map[string]any) map[string]any {
	form := map[string]any{
		"customer_name": "Aisyah",
		"phone":         "012-345 6789",
		"party_size":    2,
		"date":          "2026-11-12",
		"time":          "19:00",
	}
	for key, value := range overrides {
		form[key] = value
	}

	return form
}

func TestBookingsFillTheSmallestFreeTableUntilTheSlotIsFull(t *testing.T) {
	client := bookingClient(t)

	type created struct {
		Data struct {
			ID        int64  `json:"id"`
			Reference string `json:"reference"`
		} `json:"data"`
	}
	first := client.PostJSON("/api/v1/reservations", reservation(nil)).
		AssertCreated().
		AssertJSONPath("data.table_label", "A").
		AssertJSONPath("data.time", "19:00").
		AssertJSONPath("data.day", "Thursday, 12 November 2026").
		AssertJSONPath("data.status", "confirmed").
		AssertJSONPath("data.source", "staff").
		AssertJSONPath("data.phone", "012-345 6789").
		AssertJSONPath("data.note", nil).
		JSON[created]()
	if !regexp.MustCompile(`^[A-Z0-9]{6}$`).MatchString(first.Data.Reference) {
		t.Errorf("reference %q is not 6 letters or digits", first.Data.Reference)
	}

	stored, err := model.Find[models.Reservation](client.Context(), first.Data.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := stored.StartsAt.UTC().Format("2006-01-02 15:04:05"); got != "2026-11-12 11:00:00" {
		t.Errorf("starts_at = %s, want 2026-11-12 11:00:00", got)
	}
	if got := stored.EndsAt.UTC().Format("2006-01-02 15:04:05"); got != "2026-11-12 12:30:00" {
		t.Errorf("ends_at = %s, want 2026-11-12 12:30:00", got)
	}

	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"time": "20:00"})).
		AssertCreated().AssertJSONPath("data.table_label", "B")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"time": "19:30"})).
		AssertUnprocessable().AssertInvalid("time")

	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"time": "20:30", "party_size": 1})).
		AssertCreated().AssertJSONPath("data.table_label", "A")

	client.GetJSON("/api/v1/reservations?date=2026-11-12").AssertOK().
		AssertJSONPath("data.date", "2026-11-12").
		AssertJSONCount("data.reservations", 3).
		AssertJSONPath("data.reservations.0.time", "19:00")
}

func TestReservationListDefaultsToTodayAndRejectsBadDates(t *testing.T) {
	client := bookingClient(t)

	client.GetJSON("/api/v1/reservations").AssertOK().
		AssertJSONPath("data.date", "2026-11-11").
		AssertJSONCount("data.reservations", 0)
	client.GetJSON("/api/v1/reservations?date=11-12-2026").AssertUnprocessable().AssertInvalid("date")
}

func TestBookingsFollowOpeningHoursAndLimits(t *testing.T) {
	client := bookingClient(t)
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"date": "2026-11-16"})).
		AssertUnprocessable().AssertJSONPath("errors.date.0", "The restaurant is closed on Monday, 16 November.")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"time": "09:30"})).
		AssertUnprocessable().AssertJSONPath("errors.time.0", "On Thursday, bookings must start between 10:00 and 20:30.")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"time": "21:00"})).
		AssertUnprocessable().AssertInvalid("time")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"date": "2026-11-11", "time": "09:00"})).
		AssertUnprocessable().AssertInvalid("time")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"date": "2026-12-31"})).
		AssertUnprocessable().AssertInvalid("date")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"party_size": 5})).
		AssertUnprocessable().AssertJSONPath("errors.party_size.0", "Our largest table seats 4 people. Please call the restaurant for bigger groups.")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"date": "2026-02-30"})).
		AssertUnprocessable().AssertInvalid("date")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"phone": "call me"})).
		AssertUnprocessable().AssertInvalid("phone")
	client.PostJSON("/api/v1/reservations", reservation(map[string]any{"customer_name": nil, "party_size": 0})).
		AssertUnprocessable().AssertInvalid("customer_name", "party_size")

	_, err := model.Query[models.BusinessProfile]().Update(client.Context(), map[string]any{"service_mode": "takeaway"})
	if err != nil {
		t.Fatal(err)
	}
	client.PostJSON("/api/v1/reservations", reservation(nil)).
		AssertUnprocessable().AssertInvalid("date")

	client.AssertDatabaseCount("reservations", 0)
}

func TestStaffUpdateBookingStatusAndKitchenCannotSeeBookings(t *testing.T) {
	client := bookingClient(t)

	type created struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	booked := client.PostJSON("/api/v1/reservations", reservation(nil)).AssertCreated().JSON[created]()
	path := fmt.Sprintf("/api/v1/reservations/%d/status", booked.Data.ID)

	client.PatchJSON(path, map[string]any{"status": "seated"}).AssertOK().AssertJSONPath("data.status", "seated")
	client.PatchJSON(path, map[string]any{"status": "cancelled"}).AssertConflict()
	client.PatchJSON(path, map[string]any{"status": "confirmed"}).AssertUnprocessable()
	client.PatchJSON("/api/v1/reservations/999999/status", map[string]any{"status": "seated"}).AssertNotFound()

	kitchen := client.Create(factories.User, factories.Role(models.RoleKitchen))
	client.ActingAs(&kitchen).GetJSON("/api/v1/reservations").AssertForbidden()
}

func TestGuestsCannotUseTheReservationRoutes(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/reservations").AssertUnauthorized()
	client.PostJSON("/api/v1/reservations", reservation(nil)).AssertUnauthorized()
}

func TestAvailabilityOffersNearbyTimesWhenASlotIsTaken(t *testing.T) {
	client := bookingClient(t)
	ctx := client.Context()
	client.PostJSON("/api/v1/reservations", reservation(nil)).AssertCreated()
	client.PostJSON("/api/v1/reservations", reservation(nil)).AssertCreated()

	slot := booking.Slot{PartySize: 2, Date: "2026-11-12", Time: "19:00"}
	availability, err := booking.Check(ctx, slot)
	if err != nil {
		t.Fatal(err)
	}
	if availability.Available || availability.Reason == nil || *availability.Reason != "All suitable tables are already booked at that time." {
		t.Fatalf("unexpected availability %+v", availability)
	}
	if want := []string{"17:00", "17:30", "20:30"}; fmt.Sprint(availability.Alternatives) != fmt.Sprint(want) {
		t.Errorf("alternatives = %v, want %v", availability.Alternatives, want)
	}

	free, err := booking.Check(ctx, booking.Slot{PartySize: 2, Date: "2026-11-13", Time: "19:00"})
	if err != nil {
		t.Fatal(err)
	}
	if !free.Available || free.Reason != nil || len(free.Alternatives) != 0 {
		t.Errorf("unexpected availability %+v", free)
	}
}

func TestBookingsCanBeFoundAndCancelledByReferenceAndPhone(t *testing.T) {
	client := bookingClient(t)
	ctx := client.Context()

	made, err := booking.Book(ctx, booking.Request{CustomerName: " Aisyah ", Phone: "012-345 6789", PartySize: 2, Date: "2026-11-12", Time: "19:00"}, booking.SourceChatbot)
	if err != nil {
		t.Fatal(err)
	}
	if made.Source != "chatbot" || made.CustomerName != "Aisyah" {
		t.Errorf("unexpected booking %+v", made)
	}

	found, err := booking.Find(ctx, " "+strings.ToLower(made.Reference), "+6012 3456789")
	if err != nil || found != nil {
		t.Errorf("a phone with a different country code must not match, got %v, %v", found, err)
	}
	found, err = booking.Find(ctx, strings.ToLower(made.Reference), "0123456789")
	if err != nil || found == nil || found.ID != made.ID {
		t.Fatalf("Find = %v, %v", found, err)
	}
	if missing, _ := booking.Find(ctx, made.Reference, "999"); missing != nil {
		t.Error("a wrong phone must not match")
	}
	if missing, _ := booking.Find(ctx, made.Reference, ""); missing != nil {
		t.Error("an empty phone must not match")
	}

	if err := booking.Cancel(ctx, found); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("reservations", map[string]any{"id": made.ID, "status": "cancelled"})
	if err := booking.Cancel(ctx, found); err == nil {
		t.Error("a cancelled booking cannot be cancelled again")
	}

	client.PostJSON("/api/v1/reservations", reservation(nil)).AssertCreated().AssertJSONPath("data.table_label", "A")
}
