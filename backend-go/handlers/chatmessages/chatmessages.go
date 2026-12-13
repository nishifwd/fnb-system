package chatmessages

import (
	"errors"
	"log/slog"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/booking"
	"app/chat"
	"app/models"
	"app/support"
)

const maxMessagesPerConversation = 30

type MessageForm struct {
	ConversationID *string `json:"conversation_id"`
	Message        string  `json:"message"`
	TableToken     *string `json:"table_token"`
}

func (f *MessageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ConversationID, rule.UUID),
		rule.Field(&f.Message, rule.Required, rule.Max(500)),
		rule.Field(&f.TableToken, rule.Max(100)),
	)
}

type Response struct {
	ConversationID string                 `json:"conversation_id"`
	Reply          string                 `json:"reply"`
	Booking        *booking.PublicSummary `json:"booking"`
	Offline        bool                   `json:"offline"`
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MessageForm]()
	if err != nil {
		return web.Fail(err)
	}

	conversation, err := findOrStart(r, form)
	if err != nil {
		return web.Fail(err)
	}

	asked, err := model.Query[models.ChatMessage]().
		WhereEq("chat_conversation_id", conversation.ID).WhereEq("role", "user").
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if asked >= maxMessagesPerConversation {
		return web.Abortf(422, "This chat is full. Start a new chat to continue.")
	}

	reply, err := chat.Answer(r, conversation, strings.TrimSpace(form.Message))
	var unavailable *chat.UnavailableError
	if errors.As(err, &unavailable) {
		slog.WarnContext(r, "Chat assistant unavailable: "+unavailable.Error())

		return offline(r, conversation)
	}
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(Response{ConversationID: conversation.PublicID, Reply: reply.Text, Booking: reply.Booking})
}

func findOrStart(r *web.Request, form MessageForm) (models.ChatConversation, error) {
	if form.ConversationID != nil {
		conversation, err := model.Query[models.ChatConversation]().WhereEq("public_id", *form.ConversationID).First(r)
		if err == nil {
			return conversation, nil
		}
		if !db.IsNotFound(err) {
			return models.ChatConversation{}, err
		}
	}

	conversation := models.ChatConversation{PublicID: str.UUID()}
	if form.TableToken != nil {
		table, err := model.Query[models.DiningTable]().WhereEq("qr_token", *form.TableToken).First(r)
		if err != nil && !db.IsNotFound(err) {
			return models.ChatConversation{}, err
		}
		if err == nil {
			conversation.DiningTableID = &table.ID
		}
	}

	return conversation, model.Create(r, &conversation)
}

func offline(r *web.Request, conversation models.ChatConversation) *web.Response {
	business, err := models.FindBusinessProfile(r)
	if err != nil {
		return web.Fail(err)
	}

	reply := "Our assistant is offline right now. Please ask our staff for help."
	if business != nil && business.Phone != nil && *business.Phone != "" {
		reply = "Our assistant is offline right now. Please call us at " + *business.Phone + " or ask our staff."
	}

	return support.Data(Response{ConversationID: conversation.PublicID, Reply: reply, Offline: true})
}
