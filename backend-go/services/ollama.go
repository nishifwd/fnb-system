package services

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
)

// Ollama holds the settings for the local Ollama server behind the customer chatbot.
type Ollama struct {
	URL        string
	ChatModel  string
	EmbedModel string
	Timeout    time.Duration
	// Think is nil to leave the model's own default; false turns off "thinking" on models that support it.
	Think         *bool
	MinSimilarity float64
}

func newOllama(env *config.Env) Ollama {
	return Ollama{
		URL:           env.String("OLLAMA_URL", "http://127.0.0.1:11434"),
		ChatModel:     env.String("OLLAMA_CHAT_MODEL", "qwen3:4b-instruct"),
		EmbedModel:    env.String("OLLAMA_EMBED_MODEL", "bge-m3"),
		Timeout:       time.Duration(env.Int("OLLAMA_TIMEOUT", 120)) * time.Second,
		Think:         thinkSetting(env),
		MinSimilarity: env.Value("CHAT_MIN_SIMILARITY", 0.5, parseSimilarity),
	}
}

func thinkSetting(env *config.Env) *bool {
	raw, _ := env.Lookup("OLLAMA_THINK")
	if strings.EqualFold(raw, "null") || strings.EqualFold(raw, "(null)") {
		return nil
	}

	think := env.Bool("OLLAMA_THINK", false)

	return &think
}

func parseSimilarity(value string) (float64, error) {
	similarity, err := strconv.ParseFloat(value, 64)
	if err != nil {
		return 0, errors.New("isn't a number")
	}

	return similarity, nil
}
