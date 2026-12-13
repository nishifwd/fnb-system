package models

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
)

// KnowledgeStaleKey is the cache key that tells the chatbot its knowledge index needs rebuilding.
const KnowledgeStaleKey = "chat-knowledge-stale"

// The cache has no "forever" lifetime, so the flag lives for a decade.
const knowledgeStaleTTL = 10 * 365 * 24 * time.Hour

// MarkKnowledgeStale flags the chatbot knowledge index for a rebuild. A cache failure is
// logged instead of failing the write that changed the knowledge.
func MarkKnowledgeStale(ctx context.Context) {
	if err := cache.Put(ctx, KnowledgeStaleKey, true, knowledgeStaleTTL); err != nil {
		slog.WarnContext(ctx, "Could not flag the chatbot knowledge as stale.", "error", err)
	}
}

// KnowledgeHooks marks the search index stale when a source record changes.
type KnowledgeHooks struct{}

func (KnowledgeHooks) Creating(ctx context.Context) error {
	MarkKnowledgeStale(ctx)
	return nil
}

func (KnowledgeHooks) Updating(ctx context.Context, _ db.Values) error {
	MarkKnowledgeStale(ctx)
	return nil
}

func (KnowledgeHooks) Deleting(ctx context.Context) error {
	MarkKnowledgeStale(ctx)
	return nil
}
