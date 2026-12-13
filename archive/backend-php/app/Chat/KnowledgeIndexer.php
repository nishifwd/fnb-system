<?php

namespace App\Chat;

use App\Models\BusinessProfile;
use App\Models\FaqEntry;
use App\Models\KnowledgeChunk;
use App\Models\MenuItem;
use Illuminate\Support\Facades\Cache;

/**
 * Builds the searchable knowledge chunks (business facts, menu, FAQ) and stores their embeddings.
 */
class KnowledgeIndexer
{
    private const STALE_KEY = 'chat-knowledge-stale';

    private const EMBED_BATCH_SIZE = 16;

    public function __construct(private OllamaClient $ollama) {}

    public static function markStale(): void
    {
        Cache::forever(self::STALE_KEY, true);
    }

    public function syncIfStale(): void
    {
        if (Cache::get(self::STALE_KEY, false) || ! KnowledgeChunk::query()->exists()) {
            $this->sync();
        }
    }

    /**
     * @return array{chunks: int, embedded: int, removed: int, error: ?string}
     */
    public function sync(): array
    {
        Cache::forget(self::STALE_KEY);
        $documents = $this->documents();
        $model = (string) config('services.ollama.embed_model');

        $removed = KnowledgeChunk::query()->whereNotIn('source_key', array_keys($documents))->delete();
        $existing = KnowledgeChunk::query()->get()->keyBy('source_key');
        $pending = [];
        foreach ($documents as $key => [$type, $content]) {
            $hash = sha1($content);
            $chunk = $existing->get($key) ?? new KnowledgeChunk(['source_key' => $key]);
            if ($chunk->exists && $chunk->content_hash === $hash && $chunk->embedding && $chunk->embedding_model === $model) {
                continue;
            }
            if (! $chunk->exists || $chunk->content_hash !== $hash) {
                $chunk->fill(['source_type' => $type, 'content' => $content, 'content_hash' => $hash, 'embedding' => null, 'embedding_model' => null])->save();
            }
            $pending[] = $chunk;
        }

        $embedded = 0;
        $error = null;
        foreach (array_chunk($pending, self::EMBED_BATCH_SIZE) as $batch) {
            try {
                $vectors = $this->ollama->embed(array_map(fn (KnowledgeChunk $chunk): string => $chunk->content, $batch));
            } catch (AssistantUnavailable $exception) {
                // Keyword search still works; try embedding again on the next sync.
                $error = $exception->getMessage();
                self::markStale();
                break;
            }
            foreach ($batch as $index => $chunk) {
                if (isset($vectors[$index]) && is_array($vectors[$index])) {
                    $chunk->update(['embedding' => $vectors[$index], 'embedding_model' => $model]);
                    $embedded++;
                }
            }
        }

        return ['chunks' => count($documents), 'embedded' => $embedded, 'removed' => $removed, 'error' => $error];
    }

    /**
     * @return array<string, array{0: string, 1: string}> source key => [source type, content]
     */
    public function documents(): array
    {
        $business = BusinessProfile::query()->first();
        $currency = $business?->currency ?? 'MYR';
        $documents = [];

        foreach (BusinessFacts::for($business) as $key => $text) {
            $documents["business:$key"] = ['business', $text];
        }
        if ($business?->about) {
            $documents['business:about'] = ['business', "About {$business->name}:\n{$business->about}"];
        }

        $items = MenuItem::query()->with('category')->orderBy('menu_category_id')->orderBy('sort_order')->get();
        $overview = [];
        foreach ($items as $item) {
            $available = $item->is_available && $item->category?->is_active;
            $text = "Menu item: {$item->name}. Category: {$item->category?->name}. Price: $currency {$item->price}.";
            if ($item->description) {
                $text .= " Description: {$item->description}.";
            }
            if ($item->is_drink) {
                $text .= ' '.$this->drinkChoices($item->drink_options ?? []);
            }
            $text .= $available ? ' Available to order now.' : ' Not available right now.';
            $documents["menu:{$item->id}"] = ['menu_item', $text];
            if ($available) {
                $overview[$item->category->name][] = "{$item->name} ($currency {$item->price})";
            }
        }
        if ($overview) {
            $lines = array_map(fn (string $category, array $names): string => "$category: ".implode(', ', $names), array_keys($overview), $overview);
            $documents['menu:overview'] = ['menu', "Full menu (what we serve):\n".implode("\n", $lines)];
        }

        foreach (FaqEntry::query()->where('is_active', true)->orderBy('sort_order')->get() as $faq) {
            $documents["faq:{$faq->id}"] = ['faq', "Question: {$faq->question}\nAnswer: {$faq->answer}"];
        }

        return $documents;
    }

    /**
     * @param  array<string, mixed>  $options
     */
    private function drinkChoices(array $options): string
    {
        $choices = array_filter([
            ($options['temperature'] ?? false) ? 'hot or iced' : null,
            ($options['sugar'] ?? false) ? 'sugar level (less, standard, more)' : null,
            ($options['ice'] ?? false) ? 'ice level' : null,
            'sizes: '.implode(', ', $options['sizes'] ?? ['standard']),
        ]);

        return 'Drink choices: '.implode('; ', $choices).'.';
    }
}
