package chat_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/model"

	"app/chat"
	"app/models"
	"app/tests"
)

type chatReply struct {
	Data struct {
		ConversationID string `json:"conversation_id"`
		Reply          string `json:"reply"`
		Booking        *struct {
			Reference string `json:"reference"`
		} `json:"booking"`
	} `json:"data"`
}

func TestAnswersWithBusinessFactsAndRetrievedKnowledge(t *testing.T) {
	client := chatClient(t)
	ollama := fakeOllama(client,
		map[string]any{"content": "<think>hmm</think>Yes, we have free wifi."},
		map[string]any{"content": "Okay, the user says thanks.\n</think>\n\nYou are welcome!"},
	)

	first := client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Is there wifi here?"}).
		AssertOK().
		AssertJSONPath("data.reply", "Yes, we have free wifi.").
		AssertJSONPath("data.offline", false).
		AssertJSONPath("data.booking", nil).
		JSON[chatReply]()

	ollama.AssertSent(func(req *httpclienttest.Request) bool {
		if !isChat(req) {
			return false
		}
		messages := messagesOf(req)
		system := contentOf(messages[0])

		return req.Data()["model"] == "qwen3:8b" &&
			req.Data()["think"] == false &&
			strings.Contains(system, "Kopi Corner") &&
			strings.Contains(system, "Muslim-friendly") &&
			strings.Contains(system, "Wednesday, 11 November 2026, 10:00") &&
			strings.Contains(system, "The restaurant is open right now") &&
			strings.Contains(system, "KNOWLEDGE (most relevant first)\n- Question: Do you have wifi?") &&
			len(messages[1]) == 2 && messages[1]["role"] == "user" && messages[1]["content"] == "Is there wifi here?"
	})
	embedded := count(t, client, model.Query[models.KnowledgeChunk]().WhereNotNull("embedding").WhereLike("source_key", "faq:%", false))
	if embedded != 1 {
		t.Errorf("embedded FAQ chunks = %d, want 1", embedded)
	}

	client.PostJSON("/api/v1/customer/chat", map[string]any{"conversation_id": first.Data.ConversationID, "message": "Thanks"}).
		AssertOK().AssertJSONPath("data.conversation_id", first.Data.ConversationID).AssertJSONPath("data.reply", "You are welcome!")
	followUp := messagesOf(chatRequests(ollama)[1])
	if len(followUp) != 4 || followUp[2]["role"] != "assistant" || followUp[2]["content"] != "Yes, we have free wifi." {
		t.Errorf("follow-up messages = %v", followUp)
	}
	if total := count(t, client, model.Query[models.ChatMessage]()); total != 4 {
		t.Errorf("stored messages = %d, want 4", total)
	}
}

func TestBooksATableThroughToolCalls(t *testing.T) {
	client := chatClient(t)
	ollama := fakeOllama(client,
		toolCall("check_booking_availability", map[string]any{"date": "2026-11-12", "time": "19:30", "party_size": 3}),
		toolCall("create_booking", map[string]any{
			"customer_name": "Aisyah", "phone": "012-345 6789", "date": "2026-11-12", "time": "19:30", "party_size": 3, "customer_confirmed": true,
		}),
		map[string]any{"content": "Your table is booked."},
	)

	reply := client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Yes please book it"}).
		AssertOK().
		AssertJSONPath("data.reply", "Your table is booked.").
		AssertJSONPath("data.booking.time", "19:30").
		AssertJSONPath("data.booking.party_size", 3).
		AssertJSONMissingPath("data.booking.phone").
		JSON[chatReply]()

	reservations, err := model.Query[models.Reservation]().Get(client.Context())
	if err != nil || len(reservations) != 1 {
		t.Fatalf("reservations = %v, %v", reservations, err)
	}
	if reservations[0].Source != "chatbot" || reservations[0].Reference != reply.Data.Booking.Reference {
		t.Errorf("reservation = %+v, reply booking = %+v", reservations[0], reply.Data.Booking)
	}
	last := messagesOf(chatRequests(ollama)[2])
	if last[3]["role"] != "tool" || !strings.Contains(contentOf(last[3]), `"available":true`) {
		t.Errorf("tool message = %v", last[3])
	}
}

func TestToolArgumentsMayArriveAsStrings(t *testing.T) {
	client := chatClient(t)
	fakeOllama(client,
		toolCall("create_booking", map[string]any{
			"customer_name": "Aisyah", "phone": "012-345 6789", "date": "2026-11-12", "time": "19:30", "party_size": "3", "customer_confirmed": "true",
		}),
		map[string]any{"content": "Booked."},
	)

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Yes"}).AssertOK().AssertJSONPath("data.booking.party_size", 3)
}

func TestBookingToolsRefuseUnconfirmedOrInvalidRequests(t *testing.T) {
	client := chatClient(t)
	ollama := fakeOllama(client,
		toolCall("create_booking", map[string]any{
			"customer_name": "Aisyah", "phone": "0123456789", "date": "2026-11-12", "time": "19:30", "party_size": 3, "customer_confirmed": false,
		}),
		toolCall("check_booking_availability", map[string]any{"date": "tomorrow", "time": "8pm", "party_size": 2}),
		toolCall("find_booking", map[string]any{"reference": "ABCDEF", "phone": "000"}),
		map[string]any{"content": "Please confirm the details first."},
	)

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Book me a table for 3 tomorrow 7:30pm"}).AssertOK()

	if total := count(t, client, model.Query[models.Reservation]()); total != 0 {
		t.Errorf("reservations = %d, want 0", total)
	}
	messages := messagesOf(chatRequests(ollama)[3])
	if len(messages) != 8 ||
		!strings.Contains(contentOf(messages[3]), "confirm before booking") ||
		!strings.Contains(contentOf(messages[5]), "date") ||
		!strings.Contains(contentOf(messages[7]), "No booking matches") {
		t.Errorf("messages = %v", messages)
	}
}

func TestAnInventedBookingReferenceTriggersACorrectionRound(t *testing.T) {
	client := chatClient(t)
	ollama := fakeOllama(client,
		map[string]any{"content": "Your booking is confirmed. Booking reference: K7M2QX"},
		toolCall("create_booking", map[string]any{
			"customer_name": "Lina", "phone": "012-777 8888", "date": "2026-11-12", "time": "19:00", "party_size": 2, "customer_confirmed": true,
		}),
		map[string]any{"content": "Done! Your booking reference is __REF__."},
	)

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Yes, confirm"}).AssertOK()

	reservations, err := model.Query[models.Reservation]().Get(client.Context())
	if err != nil || len(reservations) != 1 {
		t.Fatalf("reservations = %v, %v", reservations, err)
	}
	correction := messagesOf(chatRequests(ollama)[1])[3]
	if correction["role"] != "system" || !strings.Contains(contentOf(correction), "invented") {
		t.Errorf("correction message = %v", correction)
	}
	if reservations[0].Reference == "K7M2QX" {
		t.Error("the invented reference was used")
	}
}

func TestAReferenceInventedTwiceIsNeverShownToTheCustomer(t *testing.T) {
	client := chatClient(t)
	fakeOllama(client,
		map[string]any{"content": "Booked! Reference: AB12CD"},
		map[string]any{"content": "Booked! Reference: ZZ99ZZ"},
	)

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Yes, confirm"}).
		AssertOK().
		AssertJSONPath("data.reply", `Sorry, I could not complete that booking. Please say "confirm" to try again, or call us at 03-1111 2222.`).
		AssertJSONPath("data.booking", nil)
	if total := count(t, client, model.Query[models.Reservation]()); total != 0 {
		t.Errorf("reservations = %d, want 0", total)
	}
}

func TestReferencesTheCustomerGaveAreNotTreatedAsInvented(t *testing.T) {
	client := chatClient(t)
	ollama := fakeOllama(client, map[string]any{"content": "I could not find booking K7M2QX. Please check the reference."})

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Check booking k7m2qx please"}).
		AssertOK().
		AssertJSONPath("data.reply", "I could not find booking K7M2QX. Please check the reference.")
	if got := len(chatRequests(ollama)); got != 1 {
		t.Errorf("chat requests = %d, want 1", got)
	}
}

func TestFindsAndCancelsABookingOnlyWithTheMatchingPhone(t *testing.T) {
	client := chatClient(t)
	reservation := models.Reservation{
		Reference: "K7M2QX", CustomerName: "Daniel", Phone: "016-555 0102", PartySize: 2,
		StartsAt: at("2026-11-12 11:00:00"), EndsAt: at("2026-11-12 12:30:00"), Status: models.ReservationConfirmed, Source: "chatbot",
	}
	if err := model.Create(client.Context(), &reservation); err != nil {
		t.Fatal(err)
	}
	ollama := fakeOllama(client,
		toolCall("cancel_booking", map[string]any{"reference": "k7m2qx", "phone": "0165550199"}),
		toolCall("cancel_booking", map[string]any{"reference": "k7m2qx", "phone": "+0165550102"}),
		map[string]any{"content": "Your booking is cancelled."},
	)

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Cancel K7M2QX"}).AssertOK()

	stored, err := model.Find[models.Reservation](client.Context(), reservation.ID)
	if err != nil || stored.Status != models.ReservationCancelled {
		t.Errorf("status = %q, %v", stored.Status, err)
	}
	messages := messagesOf(chatRequests(ollama)[2])
	if !strings.Contains(contentOf(messages[3]), "No booking matches") || !strings.Contains(contentOf(messages[5]), `"cancelled":true`) {
		t.Errorf("messages = %v", messages)
	}
}

func TestTopItemsToolRanksRecentOrdersOfAvailableItems(t *testing.T) {
	client := chatClient(t)
	category := createCategory(t, client, "Mains")
	nasiLemak := createItem(t, client, category, "Nasi Lemak", "10", true, false, nil)
	flatWhite := createItem(t, client, category, "Flat White", "10", true, true, nil)
	oldSpecial := createItem(t, client, category, "Old Special", "10", false, false, nil)

	table, err := model.Query[models.DiningTable]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	order := models.Order{DiningTableID: &table.ID}
	if err := model.Create(client.Context(), &order); err != nil {
		t.Fatal(err)
	}
	for _, line := range []struct {
		item     models.MenuItem
		quantity int64
	}{{flatWhite, 2}, {nasiLemak, 5}, {oldSpecial, 9}} {
		row := models.OrderItem{OrderID: order.ID, MenuItemID: &line.item.ID, Name: line.item.Name, UnitPrice: line.item.Price, Quantity: line.quantity, LineTotal: line.item.Price}
		if err := model.Create(client.Context(), &row); err != nil {
			t.Fatal(err)
		}
	}
	ollama := fakeOllama(client, toolCall("get_top_items", map[string]any{"limit": 3}), map[string]any{"content": "Try the Nasi Lemak."})

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "What is popular?"}).AssertOK()

	tool := messagesOf(chatRequests(ollama)[1])[3]
	if want := `{"period":"last 30 days","most_ordered_first":["Nasi Lemak","Flat White"]}`; contentOf(tool) != want {
		t.Errorf("tool message = %q, want %q", contentOf(tool), want)
	}
}

func TestReturnsAFriendlyMessageWhenOllamaIsOffline(t *testing.T) {
	client := chatClient(t)
	httpclienttest.New(client).Respond("*", httpclienttest.FailedConnection())

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "What time do you open?"}).
		AssertOK().
		AssertJSONPath("data.offline", true).
		AssertJSONPath("data.booking", nil).
		AssertJSONPath("data.reply", "Our assistant is offline right now. Please call us at 03-1111 2222 or ask our staff.")
	if total := count(t, client, model.Query[models.ChatMessage]()); total != 0 {
		t.Errorf("stored messages = %d, want 0", total)
	}
}

func TestValidatesMessagesAndLimitsConversationLength(t *testing.T) {
	client := chatClient(t)
	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": strings.Repeat("a", 501)}).AssertUnprocessable().AssertInvalid("message")
	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": ""}).AssertUnprocessable().AssertInvalid("message")
	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "hi", "conversation_id": "not-a-uuid"}).AssertUnprocessable().AssertInvalid("conversation_id")

	replies := make([]map[string]any, 31)
	for i := range replies {
		replies[i] = map[string]any{"content": "ok"}
	}
	fakeOllama(client, replies...)

	conversationID := ""
	for i := range 30 {
		body := map[string]any{"message": fmt.Sprintf("hi %d", i)}
		if conversationID != "" {
			body["conversation_id"] = conversationID
		}
		conversationID = client.WithIP(fmt.Sprintf("10.0.0.%d", i+1)).PostJSON("/api/v1/customer/chat", body).
			AssertOK().JSON[chatReply]().Data.ConversationID
	}
	client.WithIP("10.0.1.1").PostJSON("/api/v1/customer/chat", map[string]any{"conversation_id": conversationID, "message": "one more"}).
		AssertUnprocessable().
		AssertJSONPath("message", "This chat is full. Start a new chat to continue.")
}

func TestChatsAreThrottledPerClient(t *testing.T) {
	client := chatClient(t)
	httpclienttest.New(client).Respond("*", httpclienttest.FailedConnection())

	for range 10 {
		client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "hello there"}).AssertOK()
	}
	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "hello there"}).AssertTooManyRequests()
}

func TestStartsConversationsAtTheTableThatScannedTheQRCode(t *testing.T) {
	client := chatClient(t)
	fakeOllama(client, map[string]any{"content": "Hello!"})
	table, err := model.Query[models.DiningTable]().First(client.Context())
	if err != nil || table.QRToken == nil {
		t.Fatalf("table = %+v, %v", table, err)
	}

	reply := client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Hello", "table_token": *table.QRToken}).
		AssertOK().JSON[chatReply]()

	conversation, err := model.Query[models.ChatConversation]().WhereEq("public_id", reply.Data.ConversationID).First(client.Context())
	if err != nil || conversation.DiningTableID == nil || *conversation.DiningTableID != table.ID {
		t.Errorf("conversation = %+v, %v", conversation, err)
	}
}

func TestFlagsUnmatchedQuestionsAndFallsBackToKeywordSearch(t *testing.T) {
	client := chatClient(t)
	httpclienttest.New(client).
		Respond("*/api/embed", httpclienttest.JSON(map[string]any{"error": `model "bge-m3" not found`}).WithStatus(404)).
		Respond("*/api/chat", httpclienttest.JSON(map[string]any{"message": map[string]any{"content": "I am not sure."}}))

	client.PostJSON("/api/v1/customer/chat", map[string]any{"message": "Do you sell durian cake today?"}).AssertOK()

	asked, err := model.Query[models.ChatMessage]().WhereEq("role", "user").First(client.Context())
	if err != nil || !asked.LowConfidence {
		t.Errorf("question = %+v, %v", asked, err)
	}

	found, err := chat.Search(client.Context(), "wifi password", 5)
	if err != nil || !found.Confident || !strings.Contains(found.Chunks[0].Content, "Do you have wifi?") {
		t.Errorf("search = %+v, %v", found, err)
	}
	embedded := count(t, client, model.Query[models.KnowledgeChunk]().WhereLike("source_key", "faq:%", false).WhereNotNull("embedding"))
	if embedded != 0 {
		t.Errorf("embedded FAQ chunks = %d, want 0", embedded)
	}
}

func TestIndexIncludesTheMenuAndSkipsUnchangedChunks(t *testing.T) {
	client := chatClient(t)
	category := createCategory(t, client, "Coffee")
	createItem(t, client, category, "Flat White", "12", true, true, &models.DrinkOptions{Temperature: true, Sizes: []string{"standard", "large"}})
	fakeOllama(client)

	first, err := chat.Sync(client.Context())
	if err != nil || first.Error != "" {
		t.Fatalf("sync = %+v, %v", first, err)
	}
	if first.Chunks != first.Embedded {
		t.Errorf("chunks = %d, embedded = %d", first.Chunks, first.Embedded)
	}

	menu, err := model.Query[models.KnowledgeChunk]().WhereLike("source_key", "menu:%", false).Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	contents := map[string]string{}
	for _, chunk := range menu {
		contents[chunk.SourceKey] = chunk.Content
	}
	item := contents[fmt.Sprintf("menu:%d", 1)]
	if !strings.Contains(item, "Flat White. Category: Coffee. Price: MYR 12.00") || !strings.Contains(item, "Drink choices: hot or iced; sizes: standard, large.") {
		t.Errorf("menu item chunk = %q", item)
	}
	if !strings.Contains(contents["menu:overview"], "Coffee: Flat White (MYR 12.00)") {
		t.Errorf("overview chunk = %q", contents["menu:overview"])
	}

	second, err := chat.Sync(client.Context())
	if err != nil || second.Embedded != 0 {
		t.Errorf("second sync = %+v, %v", second, err)
	}

	faq, err := model.Query[models.FaqEntry]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := model.Update(client.Context(), &faq, db.Values{"answer": "Yes, ask staff for the password."}); err != nil {
		t.Fatal(err)
	}
	third, err := chat.Sync(client.Context())
	if err != nil || third.Embedded != 1 {
		t.Errorf("third sync = %+v, %v", third, err)
	}
}

func TestSyncKeepsChunksAndFlagsThemStaleWhenOllamaIsDown(t *testing.T) {
	client := chatClient(t)
	httpclienttest.New(client).Respond("*", httpclienttest.FailedConnection())

	result, err := chat.Sync(client.Context())
	if err != nil || result.Error == "" || result.Embedded != 0 || result.Chunks == 0 {
		t.Fatalf("sync = %+v, %v", result, err)
	}
	if !stale(t, client) {
		t.Error("the index was not flagged for another attempt")
	}
	if stored := count(t, client, model.Query[models.KnowledgeChunk]()); stored != result.Chunks {
		t.Errorf("stored chunks = %d, want %d", stored, result.Chunks)
	}
}

func TestChangingKnowledgeFlagsTheIndexAsStale(t *testing.T) {
	client := chatClient(t)
	fakeOllama(client)
	ctx := client.Context()

	var category models.MenuCategory
	var item models.MenuItem
	steps := []struct {
		name   string
		change func() error
	}{
		{"creating a category", func() error {
			category = createCategory(t, client, "Coffee")

			return nil
		}},
		{"creating a menu item", func() error {
			item = createItem(t, client, category, "Latte", "9", true, false, nil)

			return nil
		}},
		{"updating a menu item", func() error { return model.Update(ctx, &item, db.Values{"name": "Oat Latte"}) }},
		{"updating a category", func() error { return model.Update(ctx, &category, db.Values{"name": "Hot Coffee"}) }},
		{"updating the business", func() error {
			business, err := models.FindBusinessProfile(ctx)
			if err != nil {
				return err
			}

			return model.Update(ctx, business, db.Values{"name": "Kopi Corner 2"})
		}},
		{"deleting a menu item", func() error { return model.Delete(ctx, &item) }},
		{"deleting a FAQ", func() error {
			faq, err := model.Query[models.FaqEntry]().First(ctx)
			if err != nil {
				return err
			}

			return model.Delete(ctx, &faq)
		}},
	}
	for _, step := range steps {
		if _, err := chat.Sync(ctx); err != nil {
			t.Fatal(err)
		}
		if stale(t, client) {
			t.Fatalf("a fresh index was flagged stale before %s", step.name)
		}
		if err := step.change(); err != nil {
			t.Fatalf("%s: %v", step.name, err)
		}
		if !stale(t, client) {
			t.Errorf("%s did not flag the index as stale", step.name)
		}
	}
}

func TestChatInfoDescribesTheBusiness(t *testing.T) {
	client := chatClient(t)

	client.GetJSON("/api/v1/customer/chat/info").
		AssertOK().
		AssertJSONPath("data.business_name", "Kopi Corner").
		AssertJSONPath("data.phone", "03-1111 2222").
		AssertJSONPath("data.bookings_enabled", true).
		AssertJSONPathWhere("data.brand_color", func(color string) bool { return strings.HasPrefix(color, "#") })
}

func TestChatInfoFallsBackBeforeTheBusinessIsSetUp(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/customer/chat/info").
		AssertOK().
		AssertExactJSON(map[string]any{"data": map[string]any{
			"business_name": "F&B System", "brand_color": "#173e31", "phone": nil, "bookings_enabled": false,
		}})
}
