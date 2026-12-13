package chat

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/model"

	"app/models"
	"app/services"
)

const keywordThreshold = 0.34

var stopWords = []string{
	"the", "and", "you", "your", "are", "what", "how", "can", "does", "have", "any", "for", "with", "there", "this", "that", "is", "do",
	"ada", "tak", "yang", "boleh", "apa", "ini", "itu", "nak", "kah", "dan", "untuk", "saya", "kami", "awak", "dengan",
}

var wordPattern = regexp.MustCompile(`[\p{L}\p{N}]{3,}`)

// Chunk is a piece of knowledge with how closely it matched the question.
type Chunk struct {
	Content string
	Score   float64
}

// Knowledge is what Search found; Confident is false when nothing matched well enough.
type Knowledge struct {
	Chunks    []Chunk
	Confident bool
}

// Search finds the knowledge chunks most related to a question, by embedding similarity
// when embeddings exist and by keyword overlap otherwise.
func Search(ctx context.Context, question string, limit int) (Knowledge, error) {
	chunks, err := model.Query[models.KnowledgeChunk]().OrderBy("id").Get(ctx)
	if err != nil || len(chunks) == 0 {
		return Knowledge{}, err
	}

	vectors := make([][]float64, len(chunks))
	embedded := false
	for i, chunk := range chunks {
		if !hasEmbedding(chunk) {
			continue
		}
		if err := json.Unmarshal([]byte(*chunk.Embedding), &vectors[i]); err != nil {
			vectors[i] = nil
			continue
		}
		embedded = embedded || len(vectors[i]) > 0
	}

	var queryVector []float64
	if embedded {
		queryVector, err = embedQuestion(ctx, question)
		if err != nil {
			return Knowledge{}, err
		}
	}

	words := keywords(question)
	ranked := make([]Chunk, len(chunks))
	for i, chunk := range chunks {
		var score float64
		if len(queryVector) > 0 && len(vectors[i]) > 0 {
			score = cosine(queryVector, vectors[i])
		} else {
			score = keywordScore(words, chunk.Content)
		}
		ranked[i] = Chunk{Content: chunk.Content, Score: math.Round(score*1e4) / 1e4}
	}
	slices.SortStableFunc(ranked, func(a, b Chunk) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		}

		return 0
	})
	ranked = ranked[:min(limit, len(ranked))]

	threshold := keywordThreshold
	if len(queryVector) > 0 {
		threshold = services.From(ctx).Ollama.MinSimilarity
	}

	return Knowledge{Chunks: ranked, Confident: len(ranked) > 0 && ranked[0].Score >= threshold}, nil
}

// embedQuestion returns nil when Ollama is unavailable, so search falls back to keywords.
func embedQuestion(ctx context.Context, question string) ([]float64, error) {
	vectors, err := embed(ctx, []string{question})
	var unavailable *UnavailableError
	if errors.As(err, &unavailable) {
		return nil, nil
	}
	if err != nil || len(vectors) == 0 {
		return nil, err
	}

	return vectors[0], nil
}

func cosine(a, b []float64) float64 {
	var dot, normA, normB float64
	for i := range min(len(a), len(b)) {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

func keywordScore(words []string, content string) float64 {
	if len(words) == 0 {
		return 0
	}

	haystack := strings.ToLower(content)
	matches := 0
	for _, word := range words {
		if strings.Contains(haystack, word) {
			matches++
		}
	}

	return float64(matches) / float64(len(words))
}

func keywords(text string) []string {
	var words []string
	for _, word := range wordPattern.FindAllString(strings.ToLower(text), -1) {
		if !slices.Contains(stopWords, word) && !slices.Contains(words, word) {
			words = append(words, word)
		}
	}

	return words
}
