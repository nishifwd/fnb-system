package chat_test

import (
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func id(value int64) string { return strconv.FormatInt(value, 10) }

var at = tests.At

func ptr(value string) *string { return &value }

// chatClient is a Wednesday 11 November 2026, 10:00 in Kuala Lumpur, with a business, a table and a wifi FAQ.
func chatClient(t *testing.T) *laraveltest.Client {
	t.Helper()

	client := tests.New(t, laraveltest.Env(map[string]string{
		"OLLAMA_CHAT_MODEL":   "qwen3:8b",
		"OLLAMA_THINK":        "false",
		"CHAT_MIN_SIMILARITY": "0.5",
	}))
	client.TravelTo(at("2026-11-11 02:00:00"))

	open := models.DayHours{Open: ptr("09:00"), Close: ptr("22:00")}
	hours := map[string]models.DayHours{}
	for _, day := range models.Days {
		hours[day] = open
	}
	week := db.NewJSON(hours)
	client.Create(factories.BusinessProfile, func(business *models.BusinessProfile) {
		business.Name = "Kopi Corner"
		business.Phone = ptr("03-1111 2222")
		business.OpeningHours = &week
		business.HalalStatus = "muslim_friendly"
	})
	client.Create(factories.DiningTable, func(table *models.DiningTable) {
		table.Label = "T1"
		table.Capacity = 4
	})
	client.Create(factories.FaqEntry, func(faq *models.FaqEntry) {
		faq.Question = "Do you have wifi?"
		faq.Answer = "Yes, the password is on the counter."
	})

	return client
}

// fakeOllama answers embeddings with [1,0] for text about wifi and [0,1] otherwise, and chat with the given messages in turn.
func fakeOllama(client *laraveltest.Client, chatMessages ...map[string]any) *httpclienttest.Fake {
	answers := make([]httpclienttest.Answer, 0, len(chatMessages))
	for _, message := range chatMessages {
		full := map[string]any{"role": "assistant", "content": ""}
		for key, value := range message {
			full[key] = value
		}
		answers = append(answers, httpclienttest.JSON(map[string]any{"message": full}))
	}

	return httpclienttest.New(client).
		Respond("*/api/embed", httpclienttest.AnswerFunc(embedWifiOnly)).
		Respond("*/api/chat", httpclienttest.NewSequence(answers...))
}

func embedWifiOnly(req *httpclienttest.Request) httpclienttest.Answer {
	inputs, _ := req.Data()["input"].([]any)
	vectors := make([][]float64, 0, len(inputs))
	for _, input := range inputs {
		text, _ := input.(string)
		if strings.Contains(strings.ToLower(text), "wifi") {
			vectors = append(vectors, []float64{1, 0})
		} else {
			vectors = append(vectors, []float64{0, 1})
		}
	}

	return httpclienttest.JSON(map[string]any{"embeddings": vectors})
}

func toolCall(name string, arguments map[string]any) map[string]any {
	return map[string]any{"tool_calls": []any{map[string]any{"function": map[string]any{"name": name, "arguments": arguments}}}}
}

func isChat(req *httpclienttest.Request) bool { return strings.HasSuffix(req.URL, "/api/chat") }

func chatRequests(fake *httpclienttest.Fake) []*httpclienttest.Request {
	var requests []*httpclienttest.Request
	for _, req := range fake.Sent() {
		if isChat(req) {
			requests = append(requests, req)
		}
	}

	return requests
}

func messagesOf(req *httpclienttest.Request) []map[string]any {
	raw, _ := req.Data()["messages"].([]any)
	messages := make([]map[string]any, 0, len(raw))
	for _, entry := range raw {
		message, _ := entry.(map[string]any)
		messages = append(messages, message)
	}

	return messages
}

func contentOf(message map[string]any) string {
	content, _ := message["content"].(string)

	return content
}

func count[T any](t *testing.T, client *laraveltest.Client, query *model.Builder[T]) int {
	t.Helper()

	total, err := query.Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return total
}

func createCategory(t *testing.T, client *laraveltest.Client, name string) models.MenuCategory {
	t.Helper()

	return client.Create(factories.MenuCategory, func(category *models.MenuCategory) { category.Name = name })
}

func createItem(t *testing.T, client *laraveltest.Client, category models.MenuCategory, name, price string, available, drink bool, options *models.DrinkOptions) models.MenuItem {
	t.Helper()

	item := client.Create(factories.MenuItem, factories.InCategory(category), func(item *models.MenuItem) {
		item.Name = name
		item.Price = numeric.MustParse(price)
		item.IsDrink = drink
		if options != nil {
			item.DrinkOptions = &db.JSON[models.DrinkOptions]{V: *options}
		}
	})
	if !available {
		if err := model.Update(client.Context(), &item, db.Values{"is_available": false}); err != nil {
			t.Fatal(err)
		}
	}

	return item
}

func stale(t *testing.T, client *laraveltest.Client) bool {
	t.Helper()

	flagged, err := cache.Has(client.Context(), models.KnowledgeStaleKey)
	if err != nil {
		t.Fatal(err)
	}

	return flagged
}
