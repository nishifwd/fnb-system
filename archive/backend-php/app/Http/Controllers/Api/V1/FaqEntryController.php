<?php

namespace App\Http\Controllers\Api\V1;

use App\Http\Controllers\Controller;
use App\Models\ChatMessage;
use App\Models\FaqEntry;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Http\Response;

class FaqEntryController extends Controller
{
    public function index(): JsonResponse
    {
        return response()->json(['data' => FaqEntry::query()->orderBy('sort_order')->orderBy('id')->get()
            ->map(fn (FaqEntry $entry): array => $this->summary($entry))]);
    }

    public function store(Request $request): JsonResponse
    {
        $entry = FaqEntry::query()->create($this->validatedData($request));

        return response()->json(['data' => $this->summary($entry)], 201);
    }

    public function update(Request $request, FaqEntry $faqEntry): JsonResponse
    {
        $faqEntry->update($this->validatedData($request, $faqEntry));

        return response()->json(['data' => $this->summary($faqEntry)]);
    }

    public function destroy(FaqEntry $faqEntry): Response
    {
        $faqEntry->delete();

        return response()->noContent();
    }

    /**
     * Recent customer questions the assistant could not match to stored knowledge.
     */
    public function unanswered(): JsonResponse
    {
        return response()->json(['data' => ChatMessage::query()
            ->where('role', 'user')->where('low_confidence', true)
            ->latest()->limit(50)->get()
            ->map(fn (ChatMessage $message): array => [
                'id' => $message->id,
                'question' => $message->content,
                'asked_at' => $message->created_at?->toIso8601String(),
            ])]);
    }

    /** @return array{question: string, answer: string, is_active: bool, sort_order: int} */
    private function validatedData(Request $request, ?FaqEntry $entry = null): array
    {
        $data = $request->validate([
            'question' => ['required', 'string', 'max:500'],
            'answer' => ['required', 'string', 'max:3000'],
            'is_active' => ['required', 'boolean'],
        ]);
        $data['sort_order'] = $entry?->sort_order ?? ((FaqEntry::query()->max('sort_order') ?? -1) + 1);

        return $data;
    }

    /** @return array<string, mixed> */
    private function summary(FaqEntry $entry): array
    {
        return [
            'id' => $entry->id,
            'question' => $entry->question,
            'answer' => $entry->answer,
            'is_active' => $entry->is_active,
            'sort_order' => $entry->sort_order,
        ];
    }
}
