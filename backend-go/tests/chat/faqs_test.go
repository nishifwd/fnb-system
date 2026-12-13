package chat_test

import (
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestManagersManageFaqsAndSeeUnansweredQuestions(t *testing.T) {
	client := tests.New(t)
	manager := client.Create(factories.User, factories.Role(models.RoleManager))
	client = client.ActingAs(&manager)

	type created struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	faq := client.PostJSON("/api/v1/faqs", map[string]any{"question": "Wifi?", "answer": "Yes, free.", "is_active": true}).
		AssertCreated().AssertJSONPath("data.sort_order", 0).JSON[created]()
	client.PostJSON("/api/v1/faqs", map[string]any{"question": "Parking?", "answer": "Street parking.", "is_active": false}).
		AssertCreated().AssertJSONPath("data.sort_order", 1).AssertJSONPath("data.is_active", false)

	client.PutJSON("/api/v1/faqs/"+id(faq.Data.ID), map[string]any{"question": "Do you have wifi?", "answer": "Yes.", "is_active": true}).
		AssertOK().AssertJSONPath("data.question", "Do you have wifi?").AssertJSONPath("data.sort_order", 0)
	client.PostJSON("/api/v1/faqs", map[string]any{"question": "", "answer": "", "is_active": true}).
		AssertUnprocessable().AssertInvalid("question", "answer")
	client.PostJSON("/api/v1/faqs", map[string]any{"question": "Q", "answer": "A"}).
		AssertUnprocessable().AssertInvalid("is_active")
	client.GetJSON("/api/v1/faqs").AssertOK().AssertJSONCount("data", 2).AssertJSONPath("data.0.question", "Do you have wifi?")
	client.DeleteJSON("/api/v1/faqs/" + id(faq.Data.ID)).AssertNoContent()

	conversation := client.Create(factories.ChatConversation)
	client.Create(factories.ChatMessage, factories.InConversation(conversation), factories.LowConfidence, func(m *models.ChatMessage) {
		m.Content = "Do you sell durian cake?"
	})
	client.Create(factories.ChatMessage, factories.InConversation(conversation), func(m *models.ChatMessage) {
		m.Content = "What time do you open?"
	})
	client.GetJSON("/api/v1/faqs/unanswered").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.question", "Do you sell durian cake?").
		AssertJSONPathWhere("data.0.asked_at", func(at string) bool { return len(at) == len("2026-11-11T10:00:00+00:00") })

	waiter := client.Create(factories.User, factories.Role(models.RoleWaiter))
	client.ActingAs(&waiter).GetJSON("/api/v1/faqs").AssertForbidden()
	client.ActingAs(&waiter).GetJSON("/api/v1/faqs/unanswered").AssertForbidden()
}

func TestGuestsCannotReadFaqs(t *testing.T) {
	tests.New(t).GetJSON("/api/v1/faqs").AssertUnauthorized()
}
