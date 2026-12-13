package commands

import (
	"context"

	"go.laravel.com/console"

	"app/chat"
)

// IndexChatKnowledge rebuilds the chatbot knowledge index.
type IndexChatKnowledge struct{}

func (*IndexChatKnowledge) Name() string { return "chat:index" }
func (*IndexChatKnowledge) Description() string {
	return "Rebuild the chatbot knowledge index (business facts, menu, FAQ) with local Ollama embeddings"
}

func (*IndexChatKnowledge) Run(ctx context.Context, c *console.Console) error {
	result, err := chat.Sync(ctx)
	if err != nil {
		return err
	}

	c.Infof("Knowledge chunks: %d · newly embedded: %d · removed: %d", result.Chunks, result.Embedded, result.Removed)
	if result.Error == "" {
		return nil
	}

	c.Warn(result.Error)
	c.Warn("Chunks were saved without embeddings, so the chatbot falls back to keyword search until Ollama is running.")

	return console.Exit(1)
}
