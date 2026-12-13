package seeders

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/booking"
	"app/chat"
	"app/models"
)

const (
	demoOrderNote   = "Demo order for chatbot best sellers"
	demoBookingNote = "Demo booking"
)

// ChatDemo adds fictional sample data for testing the customer chatbot: hours, halal note, FAQs,
// a month of paid orders (so best sellers exist), and upcoming bookings.
var ChatDemo = laravel.Seeder{Name: "chat_demo", Run: chatDemo}

func chatDemo(ctx context.Context) error {
	business, err := models.FindBusinessProfile(ctx)
	if err != nil {
		return err
	}
	if business == nil {
		slog.WarnContext(ctx, "Run the business profile seeder first.")

		return nil
	}

	if err := seedBusinessDetails(ctx, business); err != nil {
		return err
	}
	if err := seedFaqs(ctx); err != nil {
		return err
	}
	if err := seedDemoOrders(ctx, *business); err != nil {
		return err
	}
	refreshed, err := model.Fresh(ctx, business)
	if err != nil {
		return err
	}
	if err := seedDemoReservations(ctx, refreshed); err != nil {
		return err
	}

	result, err := chat.Sync(ctx)
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "Chat knowledge indexed.", "chunks", result.Chunks, "embedded", result.Embedded)
	if result.Error != "" {
		slog.WarnContext(ctx, result.Error+" Run `chat:index` after starting Ollama.")
	}

	return nil
}

func seedBusinessDetails(ctx context.Context, business *models.BusinessProfile) error {
	updates := db.Values{}
	if business.OpeningHours == nil || len(business.OpeningHours.V) == 0 {
		weekday := models.DayHours{Open: new("10:00"), Close: new("22:00")}
		weekend := models.DayHours{Open: new("09:00"), Close: new("23:00")}
		updates["opening_hours"] = db.NewJSON(map[string]models.DayHours{
			"mon": {Closed: true},
			"tue": weekday, "wed": weekday, "thu": weekday,
			"fri": {Open: new("10:00"), Close: new("23:00")},
			"sat": weekend, "sun": weekend,
		})
	}
	if business.HalalStatus == "not_stated" && (business.HalalNote == nil || *business.HalalNote == "") {
		updates["halal_status"] = "muslim_friendly"
		updates["halal_note"] = "Sample data: we do not serve pork or alcohol, and our chicken and beef come from halal-certified suppliers. Our own halal certification application is in progress."
	}
	if business.About == nil || *business.About == "" {
		updates["about"] = "Sample data: a cosy neighbourhood café serving specialty coffee, Malaysian favourites like nasi lemak, and fresh pastries baked every morning. Good for work, family meals, and small gatherings."
	}
	if len(updates) == 0 {
		return nil
	}

	return model.Update(ctx, business, updates)
}

func seedFaqs(ctx context.Context) error {
	faqs := [][2]string{
		{"Is there parking nearby?", "Yes. There is street parking in front of the café and a public car park about 2 minutes away on foot. Parking is free after 7 pm."},
		{"Do you have wifi?", "Yes, free wifi is available for customers. Ask our staff for the password."},
		{"Which payment methods do you accept?", "We accept cash, debit and credit cards, and QR payment (DuitNow) at the counter."},
		{"Is there a prayer room (surau)?", "We do not have our own surau, but the mall next door has a surau on the ground floor."},
		{"Do you deliver?", "We do not deliver ourselves. You can order takeaway at the counter and collect it."},
		{"Can I celebrate a birthday or hold a small event?", "Yes. Book a table for up to 6 people through this chat. For bigger groups or private events, please call us."},
		{"Can I bring my own birthday cake?", "Yes, you can bring your own cake. There is no cake-cutting fee for groups that book a table."},
		{"Do you have baby chairs?", "Yes, we have two baby chairs. Mention it in your booking note so we can keep one ready."},
		{"Are pets allowed?", "Small pets on a leash are welcome at our outdoor tables only."},
		{"Do you have vegetarian options?", "Yes. The Egg Mayo Toast, Butter Croissant, and Banana Bread are vegetarian. Our nasi lemak sambal contains anchovies."},
		{"Do your dishes contain nuts?", "Our nasi lemak is served with peanuts. Tell our staff about any allergy before ordering, because our kitchen handles nuts, eggs, dairy, and gluten."},
		{"Is the food spicy?", "Only the nasi lemak sambal is spicy. You can ask for sambal on the side."},
		{"Is there a service charge?", "Any service charge and tax are shown on your bill and calculated at checkout."},
		{"Can I book a table?", "Yes. Tell me the date, time, number of people, your name, and phone number, and I will check for a free table."},
		{"How long can we stay after booking?", "Each booking holds the table for 90 minutes. If nobody is waiting, you are welcome to stay longer."},
		{"Is the café wheelchair accessible?", "Yes. The entrance has a ramp and our indoor area is on the ground floor."},
		{"Can I order online for dine-in?", "Yes. After staff seat your table, scan the QR code on the table to order from your phone."},
		{"Ada tempat letak kereta?", "Ada. Terdapat parkir tepi jalan di depan kafe dan tempat letak kereta awam kira-kira 2 minit berjalan kaki."},
		{"Boleh bayar guna QR?", "Boleh. Kami terima tunai, kad, dan bayaran QR (DuitNow) di kaunter."},
		{"Ada menu untuk kanak-kanak?", "Tiada menu khas kanak-kanak, tetapi Egg Mayo Toast dan Banana Bread sesuai untuk kanak-kanak."},
	}

	for sortOrder, faq := range faqs {
		_, _, err := model.FirstOrCreate[models.FaqEntry](ctx,
			db.Values{"question": faq[0]},
			db.Values{"answer": faq[1], "is_active": true, "sort_order": sortOrder},
		)
		if err != nil {
			return err
		}
	}

	return nil
}

func seedDemoOrders(ctx context.Context, business models.BusinessProfile) error {
	seeded, err := model.Query[models.Order]().WhereEq("note", demoOrderNote).Exists(ctx)
	if err != nil || seeded {
		return err
	}

	// Weighted so a few items are clear best sellers.
	weights := []struct {
		name   string
		weight int
	}{
		{"Nasi Lemak", 30}, {"Flat White", 25}, {"Iced Matcha Latte", 18}, {"Chicken Sandwich", 12},
		{"Butter Croissant", 10}, {"Americano", 8}, {"Lemon Iced Tea", 6}, {"Egg Mayo Toast", 4},
		{"Banana Bread", 3}, {"Espresso", 2}, {"Bottled Water", 2},
	}
	names := make([]string, 0, len(weights))
	for _, entry := range weights {
		names = append(names, entry.name)
	}
	found, err := model.Query[models.MenuItem]().WhereIn("name", names).Get(ctx)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		slog.WarnContext(ctx, "Run the menu item seeder first to create demo orders.")

		return nil
	}
	items := make(map[string]models.MenuItem, len(found))
	for _, item := range found {
		items[item.Name] = item
	}

	var pool []string
	for _, entry := range weights {
		if _, ok := items[entry.name]; ok {
			pool = append(pool, slices.Repeat([]string{entry.name}, entry.weight)...)
		}
	}

	random := rand.New(rand.NewPCG(2026, 2026))
	customers := []string{"Aisyah", "Daniel", "Priya", "Hafiz", "Mei Ling", "Arjun", "Nurul", "Kevin", "Siti", "Farid"}
	methods := []string{"cash", "card", "qr"}
	now := date.Now(ctx)

	for index := range 60 {
		createdAt := now.AddDate(0, 0, -random.IntN(30)).Add(-time.Duration(random.IntN(601)) * time.Minute)
		paidAt := createdAt.Add(40 * time.Minute)
		pickupName := customers[index%len(customers)]

		var lines []models.OrderItem
		total := numeric.FromInt(0)
		for range 1 + random.IntN(4) {
			item := items[pool[random.IntN(len(pool))]]
			quantity := int64(1 + random.IntN(2))
			lineTotal := item.Price.Mul(numeric.FromInt(quantity)).Round(2)
			total = total.Add(lineTotal)

			line := models.OrderItem{
				MenuItemID: &item.ID, Name: item.Name, UnitPrice: item.Price.Round(2), Quantity: quantity,
				LineTotal: lineTotal, IsDrink: item.IsDrink, Status: models.OrderServed,
			}
			if item.IsDrink {
				preparation := db.NewJSON(models.Preparation{Size: "standard"})
				line.Preparation = &preparation
			}
			lines = append(lines, line)
		}

		zero := numeric.FromInt(0).Round(2)
		total = total.Round(2)
		order := models.Order{
			Status:                   models.OrderServed,
			OrderType:                models.Takeaway,
			PickupName:               &pickupName,
			Total:                    total,
			Currency:                 business.Currency,
			Note:                     new(demoOrderNote),
			Source:                   "staff",
			DiscountAmount:           zero,
			ServiceChargeAmount:      zero,
			TaxAmount:                zero,
			GrandTotal:               &total,
			ReceiptServiceChargeRate: &zero,
			ReceiptTaxRate:           &zero,
			PaymentMethod:            new(methods[random.IntN(len(methods))]),
			PaidAt:                   &paidAt,
			ReceiptBusinessName:      &business.Name,
			ReceiptBusinessPhone:     business.Phone,
			ReceiptBusinessAddress:   business.Address,
			ReceiptCurrency:          &business.Currency,
			ReceiptDestination:       new("Takeaway · " + pickupName),
			CreatedAt:                createdAt,
			UpdatedAt:                paidAt,
		}
		if err := model.Create(ctx, &order); err != nil {
			return err
		}
		for i := range lines {
			lines[i].OrderID = order.ID
			if err := model.Create(ctx, &lines[i]); err != nil {
				return err
			}
		}
	}

	return nil
}

func seedDemoReservations(ctx context.Context, business models.BusinessProfile) error {
	if business.ServiceMode == "takeaway" {
		return nil
	}
	seeded, err := model.Query[models.Reservation]().WhereLike("note", demoBookingNote+"%", false).Exists(ctx)
	if err != nil || seeded {
		return err
	}

	location := business.Location()
	now := date.Now(ctx).In(location)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, location)
	var openDays []string
	for offset := 1; offset <= 14 && len(openDays) < 6; offset++ {
		day := today.AddDate(0, 0, offset)
		if _, _, open := business.HoursOn(day); open {
			openDays = append(openDays, day.Format(time.DateOnly))
		}
	}
	if len(openDays) < 2 {
		return nil
	}

	guests := []struct {
		name, phone string
		partySize   int
		time        string
	}{
		{"Aisyah Rahman", "012-555 0101", 2, "12:30"},
		{"Daniel Tan", "016-555 0102", 4, "19:00"},
		{"Priya Nair", "017-555 0103", 2, "15:00"},
		{"Hafiz Ismail", "013-555 0104", 6, "18:30"},
		{"Mei Ling Wong", "011-555 0105", 3, "13:00"},
		{"Arjun Kumar", "019-555 0106", 2, "20:30"},
	}
	for index, guest := range guests {
		if _, err := tryBooking(ctx, guest.name, guest.phone, guest.partySize, openDays[index%len(openDays)], guest.time); err != nil {
			return err
		}
	}

	// Fill every table at 20:00 on the second open day, so "fully booked" can be tested.
	fullDay := openDays[1]
	fillers := [][2]string{{"Nurul Huda", "012-555 0107"}, {"Kevin Lim", "016-555 0108"}, {"Siti Aminah", "017-555 0109"}, {"Farid Hassan", "013-555 0110"}}
	for _, filler := range fillers {
		booked, err := tryBooking(ctx, filler[0], filler[1], 2, fullDay, "20:00")
		if err != nil {
			return err
		}
		if !booked {
			break
		}
	}
	slog.InfoContext(ctx, "Demo bookings added.", "fully_booked", fullDay+" 20:00")

	return nil
}

// tryBooking reports false when the booking rules refuse the slot.
func tryBooking(ctx context.Context, name, phone string, partySize int, day, clock string) (bool, error) {
	note := demoBookingNote
	_, err := booking.Book(ctx, booking.Request{CustomerName: name, Phone: phone, PartySize: partySize, Date: day, Time: clock, Note: &note}, booking.SourceStaff)

	var refused *web.InputError
	if errors.As(err, &refused) {
		return false, nil
	}

	return err == nil, err
}
