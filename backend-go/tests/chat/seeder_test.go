package chat_test

import (
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/booking"
	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/popularity"
	"app/tests"
)

func TestChatDemoSeederAddsBestSellersBookingsAndFaqsOnce(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(at("2026-11-11 02:00:00"))
	httpclienttest.New(client).Respond("*", httpclienttest.FailedConnection())
	client.Create(factories.BusinessProfile)
	client.Create(factories.DiningTable, func(table *models.DiningTable) { table.Capacity = 6 })
	client.Create(factories.DiningTable, func(table *models.DiningTable) { table.Capacity = 6 })
	client.Seed("menu_items")
	ctx := client.Context()

	for range 2 {
		if err := seeders.ChatDemo.Run(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if orders := count(t, client, model.Query[models.Order]().WhereEq("note", "Demo order for chatbot best sellers")); orders != 60 {
		t.Errorf("demo orders = %d, want 60", orders)
	}
	if faqs := count(t, client, model.Query[models.FaqEntry]()); faqs != 20 {
		t.Errorf("faqs = %d, want 20", faqs)
	}
	if bookings := count(t, client, model.Query[models.Reservation]()); bookings < 6 {
		t.Errorf("demo bookings = %d, want at least 6", bookings)
	}
	fullDay, err := booking.Check(ctx, booking.Slot{PartySize: 2, Date: "2026-11-13", Time: "20:00"})
	if err != nil || fullDay.Available {
		t.Errorf("the second open day at 20:00 = %+v, %v; want fully booked", fullDay, err)
	}
	business, err := models.FindBusinessProfile(ctx)
	if err != nil || business.HalalStatus != "muslim_friendly" || business.OpeningHours == nil || business.About == nil {
		t.Errorf("business = %+v, %v", business, err)
	}
	best, err := popularity.TopItemNames(ctx, 1, popularity.DefaultDays)
	if err != nil || len(best) != 1 || best[0] != "Nasi Lemak" {
		t.Errorf("best seller = %v, %v", best, err)
	}
	if chunks := count(t, client, model.Query[models.KnowledgeChunk]()); chunks == 0 {
		t.Error("the knowledge index was not built")
	}
}
