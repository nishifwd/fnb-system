<?php

namespace App\Chat;

use App\Models\KnowledgeChunk;
use Illuminate\Support\Str;

/**
 * Finds the knowledge chunks most related to a customer question.
 * Uses embeddings when available and falls back to keyword overlap.
 */
class KnowledgeSearch
{
    private const KEYWORD_THRESHOLD = 0.34;

    private const STOP_WORDS = [
        'the', 'and', 'you', 'your', 'are', 'what', 'how', 'can', 'does', 'have', 'any', 'for', 'with', 'there', 'this', 'that', 'is', 'do',
        'ada', 'tak', 'yang', 'boleh', 'apa', 'ini', 'itu', 'nak', 'kah', 'dan', 'untuk', 'saya', 'kami', 'awak', 'dengan',
    ];

    public function __construct(private OllamaClient $ollama) {}

    /**
     * @return array{chunks: list<array{content: string, score: float}>, confident: bool}
     */
    public function search(string $question, int $limit = 5): array
    {
        $chunks = KnowledgeChunk::query()->get(['source_key', 'content', 'embedding']);
        if ($chunks->isEmpty()) {
            return ['chunks' => [], 'confident' => false];
        }

        $vector = null;
        if ($chunks->contains(fn (KnowledgeChunk $chunk): bool => $chunk->embedding !== null)) {
            try {
                $vector = $this->ollama->embed([$question])[0] ?? null;
            } catch (AssistantUnavailable) {
                $vector = null;
            }
        }

        $ranked = $chunks->map(fn (KnowledgeChunk $chunk): array => [
            'content' => $chunk->content,
            'score' => round($vector && $chunk->embedding
                ? $this->cosine($vector, $chunk->embedding)
                : $this->keywordScore($question, $chunk->content), 4),
        ])->sortByDesc('score')->take($limit)->values();

        $threshold = $vector ? (float) config('services.ollama.min_similarity') : self::KEYWORD_THRESHOLD;

        return ['chunks' => $ranked->all(), 'confident' => ($ranked->first()['score'] ?? 0) >= $threshold];
    }

    /**
     * @param  list<float>  $a
     * @param  list<float>  $b
     */
    private function cosine(array $a, array $b): float
    {
        $dot = 0.0;
        $normA = 0.0;
        $normB = 0.0;
        $length = min(count($a), count($b));
        for ($i = 0; $i < $length; $i++) {
            $dot += $a[$i] * $b[$i];
            $normA += $a[$i] ** 2;
            $normB += $b[$i] ** 2;
        }

        return $normA > 0 && $normB > 0 ? $dot / (sqrt($normA) * sqrt($normB)) : 0.0;
    }

    private function keywordScore(string $question, string $content): float
    {
        $words = $this->words($question);
        if (! $words) {
            return 0.0;
        }
        $haystack = Str::lower($content);
        $matches = count(array_filter($words, fn (string $word): bool => str_contains($haystack, $word)));

        return $matches / count($words);
    }

    /**
     * @return list<string>
     */
    private function words(string $text): array
    {
        preg_match_all('/[\p{L}\p{N}]{3,}/u', Str::lower($text), $found);

        return array_values(array_unique(array_diff($found[0], self::STOP_WORDS)));
    }
}
