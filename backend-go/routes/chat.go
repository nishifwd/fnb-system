package routes

import (
	"go.laravel.com/routing"

	"app/handlers/chatinfo"
	"app/handlers/chatmessages"
	"app/handlers/faqs"
	"app/handlers/unansweredquestions"
	"app/support"
)

func chat(g Groups) {
	g.Public.Middleware(support.CustomerCatalog).Get("/customer/chat/info", chatinfo.Show)
	g.Public.Middleware(support.CustomerChat).Post("/customer/chat", chatmessages.Store)

	g.Workspace.Get("/faqs/unanswered", unansweredquestions.Index)
	g.Workspace.Resource("faqs", routing.Resource{
		Index:   faqs.Index,
		Store:   faqs.Store,
		Update:  faqs.Update,
		Destroy: faqs.Destroy,
	})
}
