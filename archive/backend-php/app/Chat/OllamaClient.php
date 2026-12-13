<?php

namespace App\Chat;

use Illuminate\Http\Client\ConnectionException;
use Illuminate\Http\Client\PendingRequest;
use Illuminate\Http\Client\RequestException;
use Illuminate\Support\Facades\Http;

/**
 * Talks to a local Ollama server (https://ollama.com). Nothing leaves this computer.
 */
class OllamaClient
{
    /**
     * @param  list<array<string, mixed>>  $messages
     * @param  list<array<string, mixed>>  $tools
     * @return array{role?: string, content?: string, tool_calls?: list<array<string, mixed>>}
     */
    public function chat(array $messages, array $tools = []): array
    {
        $payload = [
            'model' => config('services.ollama.chat_model'),
            'messages' => $messages,
            'stream' => false,
            'keep_alive' => '30m',
            'options' => ['temperature' => 0.2, 'num_ctx' => 8192],
        ];
        if ($tools) {
            $payload['tools'] = $tools;
        }
        if (config('services.ollama.think') !== null) {
            $payload['think'] = (bool) config('services.ollama.think');
        }

        return $this->post('/api/chat', $payload)['message'] ?? [];
    }

    /**
     * @param  list<string>  $inputs
     * @return list<list<float>>
     */
    public function embed(array $inputs): array
    {
        return $this->post('/api/embed', [
            'model' => config('services.ollama.embed_model'),
            'input' => $inputs,
            'keep_alive' => '30m',
        ])['embeddings'] ?? [];
    }

    /**
     * @param  array<string, mixed>  $payload
     * @return array<string, mixed>
     */
    private function post(string $path, array $payload): array
    {
        try {
            return $this->http()->post($path, $payload)->throw()->json() ?? [];
        } catch (ConnectionException $exception) {
            throw new AssistantUnavailable('Ollama is not reachable at '.config('services.ollama.url').'. Start Ollama and try again.', previous: $exception);
        } catch (RequestException $exception) {
            $detail = $exception->response->json('error') ?? $exception->getMessage();
            throw new AssistantUnavailable('Ollama returned an error: '.$detail, previous: $exception);
        }
    }

    private function http(): PendingRequest
    {
        return Http::baseUrl(rtrim((string) config('services.ollama.url'), '/'))
            ->acceptJson()
            ->connectTimeout(3)
            ->timeout((int) config('services.ollama.timeout'));
    }
}
