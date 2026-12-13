package chat

import (
	"context"
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const embedBatchSize = 16

// syncing keeps concurrent requests from rebuilding the index at the same time.
var syncing sync.Mutex

// Document is one searchable piece of knowledge.
type Document struct {
	Key     string
	Type    string
	Content string
}

// SyncResult reports what a rebuild of the knowledge index did.
type SyncResult struct {
	Chunks   int
	Embedded int
	Removed  int64
	// Error is set when embeddings could not be created, so search falls back to keywords.
	Error string
}

// SyncIfStale rebuilds the index when something it is built from changed, or it was never built.
func SyncIfStale(ctx context.Context) error {
	needed, err := needsSync(ctx)
	if err != nil || !needed {
		return err
	}

	syncing.Lock()
	defer syncing.Unlock()

	needed, err = needsSync(ctx)
	if err != nil || !needed {
		return err
	}

	_, err = rebuild(ctx)

	return err
}

// Sync rebuilds the knowledge index and embeds every chunk that is new or changed.
func Sync(ctx context.Context) (SyncResult, error) {
	syncing.Lock()
	defer syncing.Unlock()

	return rebuild(ctx)
}

func needsSync(ctx context.Context) (bool, error) {
	stale, _, err := cache.Get[bool](ctx, models.KnowledgeStaleKey)
	if err != nil || stale {
		return stale, err
	}

	indexed, err := model.Query[models.KnowledgeChunk]().Exists(ctx)

	return !indexed, err
}

func rebuild(ctx context.Context) (SyncResult, error) {
	if err := cache.Forget(ctx, models.KnowledgeStaleKey); err != nil {
		return SyncResult{}, err
	}

	documents, err := Documents(ctx)
	if err != nil {
		return SyncResult{}, err
	}

	embedModel := services.From(ctx).Ollama.EmbedModel
	keys := make([]string, 0, len(documents))
	for _, document := range documents {
		keys = append(keys, document.Key)
	}

	removed, err := model.Query[models.KnowledgeChunk]().WhereNotIn("source_key", keys).Delete(ctx)
	if err != nil {
		return SyncResult{}, err
	}

	pending, err := stageChunks(ctx, documents, embedModel)
	if err != nil {
		return SyncResult{}, err
	}

	result := SyncResult{Chunks: len(documents), Removed: removed}
	for batch := range slices.Chunk(pending, embedBatchSize) {
		inputs := make([]string, 0, len(batch))
		for _, chunk := range batch {
			inputs = append(inputs, chunk.Content)
		}

		vectors, err := embed(ctx, inputs)
		if err != nil {
			var unavailable *UnavailableError
			if !errors.As(err, &unavailable) {
				return result, err
			}
			// Keyword search still works; embedding is tried again on the next sync.
			result.Error = unavailable.Error()
			models.MarkKnowledgeStale(ctx)

			break
		}

		for index := range batch {
			if index >= len(vectors) || vectors[index] == nil {
				continue
			}

			encoded, err := json.Marshal(vectors[index])
			if err != nil {
				return result, err
			}
			err = model.Update(ctx, batch[index], db.Values{"embedding": string(encoded), "embedding_model": embedModel})
			if err != nil {
				return result, err
			}
			result.Embedded++
		}
	}

	return result, nil
}

// stageChunks stores every document whose content changed and returns the chunks still needing an embedding.
func stageChunks(ctx context.Context, documents []Document, embedModel string) ([]*models.KnowledgeChunk, error) {
	existing, err := model.Query[models.KnowledgeChunk]().Get(ctx)
	if err != nil {
		return nil, err
	}
	byKey := make(map[string]*models.KnowledgeChunk, len(existing))
	for i := range existing {
		byKey[existing[i].SourceKey] = &existing[i]
	}

	var pending []*models.KnowledgeChunk
	for _, document := range documents {
		hash := fmt.Sprintf("%x", sha1.Sum([]byte(document.Content)))
		chunk := byKey[document.Key]

		switch {
		case chunk == nil:
			chunk = &models.KnowledgeChunk{SourceKey: document.Key, SourceType: document.Type, Content: document.Content, ContentHash: hash}
			if err := model.Create(ctx, chunk); err != nil {
				return nil, err
			}
		case chunk.ContentHash != hash:
			err := model.Update(ctx, chunk, db.Values{
				"source_type": document.Type, "content": document.Content, "content_hash": hash,
				"embedding": nil, "embedding_model": nil,
			})
			if err != nil {
				return nil, err
			}
		case hasEmbedding(*chunk) && chunk.EmbeddingModel != nil && *chunk.EmbeddingModel == embedModel:
			continue
		}

		pending = append(pending, chunk)
	}

	return pending, nil
}

func hasEmbedding(chunk models.KnowledgeChunk) bool {
	return chunk.Embedding != nil && *chunk.Embedding != "" && *chunk.Embedding != "[]" && *chunk.Embedding != "null"
}

// Documents lists the knowledge to index: business facts, every menu item, and the active FAQ entries.
func Documents(ctx context.Context) ([]Document, error) {
	business, err := models.FindBusinessProfile(ctx)
	if err != nil {
		return nil, err
	}

	currency := "MYR"
	if business != nil {
		currency = business.Currency
	}

	facts, err := businessFacts(ctx, business)
	if err != nil {
		return nil, err
	}
	var documents []Document
	for _, fact := range facts {
		documents = append(documents, Document{"business:" + fact.Key, "business", fact.Text})
	}
	if business != nil && business.About != nil && *business.About != "" {
		documents = append(documents, Document{"business:about", "business", fmt.Sprintf("About %s:\n%s", business.Name, *business.About)})
	}

	menu, err := menuDocuments(ctx, currency)
	if err != nil {
		return nil, err
	}
	documents = append(documents, menu...)

	faqs, err := model.Query[models.FaqEntry]().WhereEq("is_active", true).OrderBy("sort_order").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, faq := range faqs {
		documents = append(documents, Document{fmt.Sprintf("faq:%d", faq.ID), "faq", fmt.Sprintf("Question: %s\nAnswer: %s", faq.Question, faq.Answer)})
	}

	return documents, nil
}

func menuDocuments(ctx context.Context, currency string) ([]Document, error) {
	categories, err := model.Query[models.MenuCategory]().Get(ctx)
	if err != nil {
		return nil, err
	}
	categoryByID := make(map[int64]models.MenuCategory, len(categories))
	for _, category := range categories {
		categoryByID[category.ID] = category
	}

	items, err := model.Query[models.MenuItem]().OrderBy("menu_category_id").OrderBy("sort_order").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	var documents []Document
	var categoryOrder []string
	overview := map[string][]string{}
	for _, item := range items {
		category := categoryByID[item.MenuCategoryID]
		available := item.IsAvailable && category.IsActive
		price := item.Price.Round(2)

		text := fmt.Sprintf("Menu item: %s. Category: %s. Price: %s %s.", item.Name, category.Name, currency, price)
		if item.Description != nil && *item.Description != "" {
			text += fmt.Sprintf(" Description: %s.", *item.Description)
		}
		if item.IsDrink {
			text += " " + drinkChoices(item.DrinkOptions)
		}
		if available {
			text += " Available to order now."
		} else {
			text += " Not available right now."
		}
		documents = append(documents, Document{fmt.Sprintf("menu:%d", item.ID), "menu_item", text})

		if available {
			if _, seen := overview[category.Name]; !seen {
				categoryOrder = append(categoryOrder, category.Name)
			}
			overview[category.Name] = append(overview[category.Name], fmt.Sprintf("%s (%s %s)", item.Name, currency, price))
		}
	}

	if len(categoryOrder) > 0 {
		lines := make([]string, 0, len(categoryOrder))
		for _, name := range categoryOrder {
			lines = append(lines, name+": "+strings.Join(overview[name], ", "))
		}
		documents = append(documents, Document{"menu:overview", "menu", "Full menu (what we serve):\n" + strings.Join(lines, "\n")})
	}

	return documents, nil
}

func drinkChoices(options *db.JSON[models.DrinkOptions]) string {
	var drink models.DrinkOptions
	if options != nil {
		drink = options.V
	}
	sizes := drink.Sizes
	if len(sizes) == 0 {
		sizes = []string{"standard"}
	}

	var choices []string
	if drink.Temperature {
		choices = append(choices, "hot or iced")
	}
	if drink.Sugar {
		choices = append(choices, "sugar level (less, standard, more)")
	}
	if drink.Ice {
		choices = append(choices, "ice level")
	}
	choices = append(choices, "sizes: "+strings.Join(sizes, ", "))

	return "Drink choices: " + strings.Join(choices, "; ") + "."
}
