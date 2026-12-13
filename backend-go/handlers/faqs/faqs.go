package faqs

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support"
)

type Faq struct {
	ID        int64  `json:"id"`
	Question  string `json:"question"`
	Answer    string `json:"answer"`
	IsActive  bool   `json:"is_active"`
	SortOrder int64  `json:"sort_order"`
}

type FaqForm struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
	IsActive *bool  `json:"is_active"`
}

func (f *FaqForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Question, rule.Required, rule.Max(500)),
		rule.Field(&f.Answer, rule.Required, rule.Max(3000)),
		rule.Field(&f.IsActive, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	entries, err := model.Query[models.FaqEntry]().OrderBy("sort_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	resources := make([]Faq, 0, len(entries))
	for _, entry := range entries {
		resources = append(resources, resource(entry))
	}

	return support.Data(resources)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[FaqForm]()
	if err != nil {
		return web.Fail(err)
	}

	highest, err := model.Query[models.FaqEntry]().Max[*int64](r, "sort_order")
	if err != nil {
		return web.Fail(err)
	}
	sortOrder := int64(0)
	if highest != nil {
		sortOrder = *highest + 1
	}

	entry := models.FaqEntry{Question: form.Question, Answer: form.Answer, IsActive: *form.IsActive, SortOrder: sortOrder}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}

	return support.DataCreated(resource(entry))
}

func Update(r *web.Request) *web.Response {
	entry, err := model.FromRoute[models.FaqEntry](r, "faq")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[FaqForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = model.Update(r, &entry, db.Values{
		"question":  form.Question,
		"answer":    form.Answer,
		"is_active": *form.IsActive,
	})
	if err != nil {
		return web.Fail(err)
	}

	return support.Data(resource(entry))
}

func Destroy(r *web.Request) *web.Response {
	entry, err := model.FromRoute[models.FaqEntry](r, "faq")
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &entry); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

func resource(entry models.FaqEntry) Faq {
	return Faq{ID: entry.ID, Question: entry.Question, Answer: entry.Answer, IsActive: entry.IsActive, SortOrder: entry.SortOrder}
}
