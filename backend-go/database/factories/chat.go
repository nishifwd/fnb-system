package factories

import (
	"go.laravel.com/factory"
	"go.laravel.com/str"

	"app/models"
)

var FaqEntry = factory.New(func(fake *factory.Faker) models.FaqEntry {
	return models.FaqEntry{
		Question: fake.Sentence(),
		Answer:   fake.Sentence(),
		IsActive: true,
	}
})

var ChatConversation = factory.New(func(fake *factory.Faker) models.ChatConversation {
	return models.ChatConversation{PublicID: str.UUID()}
})

var ChatMessage = factory.New(func(fake *factory.Faker) models.ChatMessage {
	return models.ChatMessage{Role: "user", Content: fake.Sentence()}
})

func InConversation(conversation models.ChatConversation) func(*models.ChatMessage) {
	return func(message *models.ChatMessage) {
		message.ChatConversationID = conversation.ID
	}
}

func LowConfidence(message *models.ChatMessage) {
	message.LowConfidence = true
}
