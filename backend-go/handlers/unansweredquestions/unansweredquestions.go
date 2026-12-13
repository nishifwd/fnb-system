package unansweredquestions

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

const (
	limit         = 50
	askedAtLayout = "2006-01-02T15:04:05-07:00"
)

type Question struct {
	ID       int64  `json:"id"`
	Question string `json:"question"`
	AskedAt  string `json:"asked_at"`
}

// Index lists recent customer questions the assistant could not match to stored knowledge.
func Index(r *web.Request) *web.Response {
	messages, err := model.Query[models.ChatMessage]().
		WhereEq("role", "user").WhereEq("low_confidence", true).
		OrderByDesc("created_at").OrderByDesc("id").
		Limit(limit).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	questions := make([]Question, 0, len(messages))
	for _, message := range messages {
		questions = append(questions, Question{ID: message.ID, Question: message.Content, AskedAt: message.CreatedAt.UTC().Format(askedAtLayout)})
	}

	return support.Data(questions)
}
